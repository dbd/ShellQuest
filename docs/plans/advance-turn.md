# Plan: Fix AdvanceTurn — Explicit End-Turn Intent

## Context

`runCombatTurn` and `runExplorationTurn` each read a single intent, route it, and immediately call `AdvanceTurn()`. This means every action (move, attack) ends the turn instantly. The correct behavior is multi-intent turns: a player or AI can move, then attack, then signal end-of-turn explicitly.

Additionally, `AdvanceTurn()` directly creates and applies domain events (`TurnEnded`, `TickEffects`, `TurnStarted`) bypassing the pipeline. Per the architecture rule: the `game` package must never create its own domain events.

`IntentEndTurn` already exists in `internal/domain/intent/intents.go` but is not wired into `Route()` or any resolver.

---

## Changes

### 1. New resolver — `internal/domain/resolve/turn.go`

```go
func ResolveEndTurnIntent(_ Ctx, i intent.IntentEndTurn) ([]events.Event, error) {
    return []events.Event{
        events.TurnEnded{ActorID: i.TargetActorID},
        events.TickEffects{ActorID: i.TargetActorID},
    }, nil
}
```

### 2. Wire into `Route` — `internal/game/route.go`

Add:
```go
case intent.IntentEndTurn:
    evts, err = resolve.ResolveEndTurnIntent(g.resolveCtx(), v)
```

### 3. Simplify `AdvanceTurn` — `internal/game/turn.go`

Remove event generation. `AdvanceTurn` only advances the index and applies `TurnStarted` for the next actor:

```go
func (g *Game) AdvanceTurn() error {
    switch g.mode {
    case CombatMode:
        if g.combat.index+1 >= len(g.combat.order) {
            g.combat.round++
            g.combat.index = 0
        } else {
            g.combat.index++
        }
        g.Apply([]events.Event{events.TurnStarted{ActorID: g.CurrentActor(), TurnNumber: g.combat.round}})
    case ExplorationMode:
        if g.exploration.index+1 >= len(g.exploration.order) {
            g.exploration.index = 0
        } else {
            g.exploration.index++
        }
        g.Apply([]events.Event{events.TurnStarted{ActorID: g.CurrentActor()}})
    }
    return nil
}
```

`TurnStarted` is applied directly (not via `processEvents`) because it does not trigger reactions and its purpose is purely to reset per-turn state on the incoming actor.

### 4. Loop on intents — `internal/game/server.go`

`runCombatTurn` and `runExplorationTurn` loop until a `TurnEnded` event is seen in the processed results, then call `AdvanceTurn()`:

```go
func (s *Server) runCombatTurn(ctx ServerCtx) error {
    actor := s.game.CurrentActor()
    ctrl := s.game.controllers[actor]
    for {
        var i intent.Intent
        switch c := ctrl.(type) {
        case *controller.PlayerController:
            cmd := <-s.intents
            i = cmd.Intent
        case *controller.AIController:
            var err error
            i, err = c.NextIntent(controller.ControllerCtx{Sink: s.game.sink}, s.game.turnCtx(actor))
            if err != nil {
                return err
            }
            if i == nil {
                i = intent.IntentEndTurn{TargetActorID: actor}
            }
        default:
            return fmt.Errorf("no controller for actor %+v", actor)
        }
        evts, err := s.game.Route(i)
        if err != nil {
            s.game.sink.Emit(&trace.EventRaw{Name: "route error", Fields: map[string]any{"err": err.Error()}})
            continue
        }
        if err := s.processEvents(evts); err != nil {
            return err
        }
        for _, e := range evts {
            if _, ok := e.(events.TurnEnded); ok {
                return s.game.AdvanceTurn()
            }
        }
    }
}
```

`runExplorationTurn` follows the same pattern. The existing Engage-detection block stays but moves inside the loop.

### 5. AI end-turn and movement — `internal/controller/ai.go`

`NextIntent` must:
1. Return `IntentEndTurn` when the actor's action budget is spent
2. Move one step toward target when out of attack range (enables OA testing)
3. Return `IntentEndTurn` when out of moves and can't attack

```go
func (c AIController) NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error) {
    actor, ok := turn.State.Actors[c.actorID]
    // ... resolve actor/target/positions as now ...

    budget := actor.TurnBudget()
    distance := turn.State.World.Distance(aPos, tPos)

    // can attack?
    if budget.Actions > 0 && (distance <= 1 || withinWeaponRange(actor, distance)) {
        return attackIntent(...), nil
    }

    // end turn if no actions and no movement
    if budget.Actions == 0 {
        return intent.IntentEndTurn{TargetActorID: c.actorID}, nil
    }

    // move one step toward target if has movement budget
    if budget.Movement > 0 {
        next := turn.State.World.StepToward(aPos, tPos)
        return intent.IntentMove{TargetActorID: c.actorID, TargetPos: next}, nil
    }

    return intent.IntentEndTurn{TargetActorID: c.actorID}, nil
}
```

`World.StepToward(from, to Pos) Pos` — computes the adjacent tile one step closer to `to`. This needs to be added to `internal/domain/state/world.go` (or wherever `World` is defined).

---

## Files to Modify

1. `internal/domain/resolve/turn.go` — **new file**: `ResolveEndTurnIntent`
2. `internal/game/route.go` — add `intent.IntentEndTurn` case
3. `internal/game/turn.go` — remove event generation from `AdvanceTurn`; advance index + apply `TurnStarted` only
4. `internal/game/server.go` — `runCombatTurn` and `runExplorationTurn` loop on intents
5. `internal/controller/ai.go` — check `TurnBudget`, return `IntentEndTurn`, add move-toward logic
6. `internal/domain/state/world.go` (or equivalent) — add `StepToward(from, to Pos) Pos`

---

## Verification

- `make build` — no compilation errors
- `make test` — existing tests pass
- Manual combat: player can move then attack before ending turn; AI moves toward player across multiple intents; AI attacks when adjacent; turn advances only on explicit end-turn
- Manual OA: NPC moves away from adjacent player → player prompted for OA
