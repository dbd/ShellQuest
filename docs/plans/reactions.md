# Plan: Reactions — Remaining Work

## Status

The domain layer and server wiring are largely complete. Two issues remain.

### Already Done
- `internal/domain/types/reaction.go` — `ReactionTrigger` + constants
- `internal/domain/hooks/` — `Reaction` interface, `ReactionCtx`, `ReactionResult`, `ReactionSpec`
- `internal/domain/rules/rules.go` — `ReactionCtx`, `ReactionTarget`, updated `CanReact`
- `internal/domain/feature/manager.go` — `ReactionHooks()`
- `internal/domain/intent/intents.go` — `IntentReact`
- `internal/domain/resolve/reaction.go` — `ResolveReactIntent`
- `internal/game/route.go` — `IntentReact` case added
- `internal/game/command.go` — `ServerEvent` is an interface; `EventSnapshot`, `EventReaction`, `ReactionOption` implemented correctly as value types
- `internal/game/server.go` — `processEvents`, `reactionCtxFor`, `collectReactions` all implemented; `runCombatTurn` calls `processEvents`

---

## Fix 1: Player reaction must block on `s.intents` — `internal/game/server.go`

In `collectReactions`, the `PlayerController` case sends `EventReaction` but never reads the player's response. `ri` remains nil and the player reaction is always skipped:

```go
case *controller.PlayerController:
    s.snapshot()
    s.events <- EventReaction{...}
    // missing: cmd := <-s.intents
```

Fix — add the blocking read after sending the event:

```go
case *controller.PlayerController:
    s.snapshot()
    s.events <- EventReaction{
        EventSnapshot:   EventSnapshot{Snapshot: s.snap},
        ReactionOptions: available,
        Trigger:         rctx.Trigger,
    }
    cmd := <-s.intents
    ri = cmd.Intent
```

---

## Fix 2: Propagate `processEvents` error in `runCombatTurn` — `internal/game/server.go`

Currently the error is swallowed — only logged, never returned:

```go
if err := s.processEvents(evts); err != nil {
    s.game.sink.Emit(&trace.EventRaw{Name: "failed to processEvents"})
}
```

Fix:

```go
if err := s.processEvents(evts); err != nil {
    return err
}
```

---

## Files to Modify

1. `internal/game/server.go` — fix player reaction blocking read; propagate `processEvents` error

---

## Verification

- `make build` — no compilation errors
- `make test` — existing tests pass
