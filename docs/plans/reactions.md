# Plan: Reactions — Remaining Work

## Status

Most of the domain layer is implemented. What remains is wiring the server loop.

### Already Done
- `internal/domain/types/reaction.go` — `ReactionTrigger` + constants
- `internal/domain/hooks/` — `Reaction` interface, `ReactionCtx`, `ReactionResult`, `ReactionSpec`
- `internal/domain/rules/rules.go` — `ReactionCtx`, `ReactionTarget`, updated `CanReact`
- `internal/domain/feature/manager.go` — `ReactionHooks()`
- `internal/domain/intent/intents.go` — `IntentReact` (fields: `ReactorActorID`, `AttackActorID`, `ReactorPos`, `AttackPos`, `Trigger`, `FeatureInstanceID`)
- `internal/domain/resolve/reaction.go` — `ResolveReactIntent(ctx Ctx, i intent.IntentReact)`

### Remaining

---

## Fix 2: Fix `processEvents` — `internal/game/server.go`

Current implementation has three bugs:
1. `rtctx` typo — should be `rctx`
2. Function signature returns nothing but tries to `return err`
3. `collectReactions` is not defined

Fix the signature and bugs:

```go
func (s *Server) processEvents(evts []events.Event) error {
    stack := evts
    for len(stack) > 0 {
        ev := stack[0]
        stack = stack[1:]
        s.game.Apply([]events.Event{ev})
        if rctx := reactionCtxFor(ev); rctx != nil {
            reactions, err := s.collectReactions(rctx)
            if err != nil {
                return err
            }
            stack = append(reactions, stack...)
        }
    }
    return nil
}
```

---

## Fix 3: Fix `reactionCtxFor` — `internal/game/server.go`

Current implementation uses `TriggerAfterAttack` for all three cases. Fix `DealDamage` and `Move`:

```go
func reactionCtxFor(ev events.Event) *hooks.ReactionCtx {
    switch e := ev.(type) {
    case events.Attack:
        return &hooks.ReactionCtx{Trigger: types.TriggerAfterAttack, InitiatorActorID: e.AttackerID, ReactorActorID: e.DefenderID}
    case events.DealDamage:
        return &hooks.ReactionCtx{Trigger: types.TriggerAfterDamage, InitiatorActorID: e.AttackerID, ReactorActorID: e.DefenderID}
    case events.Move:
        return &hooks.ReactionCtx{Trigger: types.TriggerAfterMove, InitiatorActorID: e.TargetActorID}
    }
    return nil
}
```

---

## Fix 4: Implement `collectReactions` — `internal/game/server.go`

New method. Iterates combat order, collects available reaction specs, type-switches on controller to either prompt the player or auto-route for AI:

```go
func (s *Server) collectReactions(rctx *hooks.ReactionCtx) ([]events.Event, error) {
    var result []events.Event
    for _, actorID := range s.game.combat.order {
        actor, ok := s.game.state.Actor(actorID)
        if !ok {
            continue
        }
        var available []ReactionOption
        for _, h := range actor.Features().ReactionHooks() {
            spec := h.ReactionSpec()
            available = append(available, ReactionOption{
                FeatureInstanceID: spec.Key,
                Name:              spec.Name,
                Description:       spec.Description,
            })
        }
        if len(available) == 0 {
            continue
        }
        ctrl := s.game.controllers[actorID]
        var ri intent.Intent
        switch ctrl.(type) {
        case *controller.PlayerController:
            s.snapshot()
            s.events <- ServerEvent{Snapshot: s.snap, ReactionPrompt: ReactionPrompt{
                ActorID:   actorID,
                Trigger:   rctx.Trigger,
                Available: available,
            }}
            cmd := <-s.intents
            ri = cmd.Intent
        case *controller.AIController:
            apos, _ := s.game.posLookup(actorID)
            ipos, _ := s.game.posLookup(rctx.InitiatorActorID)
            ri = intent.IntentReact{
                ReactorActorID: actorID,
                AttackActorID:  rctx.InitiatorActorID,
                ReactorPos:     apos,
                AttackPos:      ipos,
                Trigger:        rctx.Trigger,
            }
        }
        if ri == nil {
            continue
        }
        evts, err := s.game.Route(ri)
        if err != nil {
            continue // non-fatal
        }
        result = append(result, evts...)
    }
    return result, nil
}
```

---

## Fix 5: Add `ReactionPrompt` to `ServerEvent` — `internal/game/command.go`

`ServerEvent` is the client boundary and must contain only serializable value types — no pointers, no internal domain types like `hooks.ReactionSpec`. Define `ReactionOption` using only `types` primitives:

```go
type ReactionOption struct {
    FeatureInstanceID types.FeatureInstanceID
    Name              string
    Description       string
}

type ReactionPrompt struct {
    ActorID   types.ActorID
    Trigger   types.ReactionTrigger
    Available []ReactionOption
}

type ServerEvent struct {
    Snapshot       Snapshot
    ReactionPrompt ReactionPrompt // zero value = no prompt
}
```

`command.go` imports only `types`. In `collectReactions`, convert `hooks.ReactionSpec` → `ReactionOption` before placing in the event:

```go
for _, h := range actor.Features().ReactionHooks() {
    spec := h.ReactionSpec()
    available = append(available, ReactionOption{
        FeatureInstanceID: spec.Key,
        Name:              spec.Name,
        Description:       spec.Description,
    })
}
```

---

## Fix 6: Wire `processEvents` into `runCombatTurn` — `internal/game/server.go`

Replace:
```go
s.game.Apply(evts)
```
With:
```go
if err := s.processEvents(evts); err != nil {
    return err
}
```

---

## Files to Modify

1. `internal/game/route.go` — add `intent.IntentReact` case
2. `internal/game/server.go` — fix `processEvents`, fix `reactionCtxFor`, add `collectReactions`, wire into `runCombatTurn`
3. `internal/game/command.go` — add `ReactionPrompt` struct + field on `ServerEvent`

---

## Verification

- `make build` — no compilation errors
- `make test` — existing tests pass
