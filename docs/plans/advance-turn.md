# Plan: Fix AdvanceTurn — Explicit End-Turn Intent

## Context

`runCombatTurn` and `runExplorationTurn` each read a single intent, route it, and immediately call `AdvanceTurn()`. This means every action (move, attack) ends the turn instantly. The correct behavior is multi-intent turns: a player or AI submits multiple intents per turn (move, attack) and signals end-of-turn explicitly.

Additionally, `AdvanceTurn()` directly creates and applies domain events (`TurnEnded`, `TickEffects`, `TurnStarted`) bypassing the pipeline. Per the architecture rule: the `game` package must never create its own domain events.

`IntentEndTurn` already exists in `internal/domain/intent/intents.go` but is not handled in `Route()` or any resolver.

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

Remove event generation. `AdvanceTurn` only advances the index and applies `TurnStarted` for the next actor. `TurnStarted` is applied directly (not via `processEvents`) because it does not trigger reactions — its sole purpose is to reset per-turn state on the incoming actor.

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

### 4. Loop on intents — `internal/game/server.go`

`runCombatTurn` loops reading intents until a `TurnEnded` event is seen in the processed results, then calls `AdvanceTurn()`. If the AI returns `nil`, treat it as `IntentEndTurn` to preserve backward compatibility during the transition.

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

`runExplorationTurn` follows the same loop pattern. The existing Engage-detection block stays inside the loop, checked after each intent.

### 5. AI end-turn and movement — `internal/controller/ai.go`

`NextIntent` must check whether the actor's action budget is spent before attacking, move toward the target when out of attack range, and return `IntentEndTurn` when nothing more can be done.

`TurnBudget` (defined in `internal/domain/types/action.go`) has field `ActionsUsed int`. An action is spent when `ActionsUsed >= 1` (actors get one action per turn).

```go
func (c AIController) NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error) {
    // resolve actor/target/positions as now ...

    budget := actor.TurnBudget()

    // action spent — end turn
    if budget.ActionsUsed >= 1 {
        return intent.IntentEndTurn{TargetActorID: c.actorID}, nil
    }

    distance := turn.State.World.Distance(aPos, tPos)

    // in melee or weapon range — attack
    if distance <= 1 || withinWeaponRange(actor, distance) {
        return attackIntent(...), nil
    }

    // move one step toward target if movement budget available
    if budget.MovementUsed == 0 {
        next := stepToward(aPos, tPos)
        return intent.IntentMove{TargetActorID: c.actorID, TargetPos: next}, nil
    }

    return intent.IntentEndTurn{TargetActorID: c.actorID}, nil
}
```

`stepToward(from, to types.Pos) types.Pos` — computes the adjacent tile one step closer on each axis (clamp delta to [-1, 0, 1] for X and Y). Pure function in `ai.go`, no world state needed. `World.Distance` already exists in `internal/domain/world/distance.go`.

Note: The current AI does not track per-turn movement budget precisely (it moves once and that exhausts `MovementUsed`). More sophisticated movement budgeting can be added later.

### 6. Reaction key handling — `internal/ui/tui/model.go`

`Update()` has no key handling for the reaction modal. When `m.frame.ReactionPending`, key presses must call `m.cl.React(featureID)` to accept or send a pass/decline to unblock the server.

The server blocks on `<-s.intents` in `collectReactions` waiting for the player's intent. A "decline" path requires an intent the server receives and skips. Add `IntentPass` to the domain and handle it in the player branch of `collectReactions` (set `ri = nil`, which causes the `if ri == nil { continue }` guard to skip reaction resolution).

```go
// in Update(), inside the tea.KeyMsg case, when m.frame.ReactionPending:
case "y":
    if len(m.frame.ReactionOptions) > 0 {
        m.cl.React(m.frame.ReactionOptions[0].FeatureInstanceID)
    }
case "n":
    m.cl.Pass()
```

`Pass()` on the client sends `IntentPass{ActorID: c.currentActor}` via `CommandIntent`.

---

## Files to Modify

1. `internal/domain/resolve/turn.go` — **new file**: `ResolveEndTurnIntent`
2. `internal/game/route.go` — add `intent.IntentEndTurn` case
3. `internal/game/turn.go` — remove event generation from `AdvanceTurn`; advance index + apply `TurnStarted` only
4. `internal/game/server.go` — `runCombatTurn` and `runExplorationTurn` loop on intents; handle `IntentPass` in `collectReactions` player branch
5. `internal/controller/ai.go` — check `TurnBudget.ActionsUsed`, return `IntentEndTurn`, add move-toward logic
6. `internal/domain/intent/intents.go` — add `IntentPass`
7. `internal/client/client.go` — add `Pass()` method
8. `internal/ui/tui/model.go` — reaction key handling in `Update()` when `m.frame.ReactionPending`

---

## Verification

- `make build` — no compilation errors
- `make test` — existing tests pass
- Manual combat: player can move then attack before ending turn with `.`; AI moves toward player across multiple intents; AI attacks when adjacent; turn advances only after explicit end-turn
- Manual OA: NPC moves away from adjacent player → player prompted; `y` fires OA; `n` skips
