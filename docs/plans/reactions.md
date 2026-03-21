# Plan: Reactions — OpportunityAttack Feature

## Context

The reaction pipeline is fully wired and `OpportunityAttack` is implemented. Two bugs remain.

Per SRD 5.2.1: when a hostile creature voluntarily leaves your melee reach, you may use your reaction to make one melee weapon attack against it. Suppressed when the mover has the Disengaged effect.

---

## Already Completed

- `internal/domain/events/move.go` — `FromPos types.Pos` added
- `internal/domain/resolve/move.go` — `FromPos: pos` set on emitted `Move` event
- `internal/domain/hooks/ctx.go` — `InitiatorFromPos types.Pos` in `ReactionCtx`; `Trigger` field in `ReactionSpec`
- `internal/domain/intent/intents.go` — `InitiatorFromPos types.Pos` in `IntentReact`
- `internal/domain/rules/rules.go` — `ReactionCtx` uses `InitiatorPos`/`InitiatorFromPos`; `CanReact` checks `InitiatorFromPos.IsAdjacent8` (was in reach) and `!InitiatorPos.IsAdjacent8` (left reach) for `TriggerAfterMove`
- `internal/domain/resolve/reaction.go` — uses `InitiatorPos`/`InitiatorFromPos` in `rules.ReactionCtx`
- `internal/game/server.go` — `reactionCtxFor` populates `InitiatorFromPos`; initiator skipped; trigger filter in `available` loop; AI case uses `actorID` (not `rctx.ReactorActorID`)
- `internal/domain/types/feature_key.go` — `FeatureOpportunityAttack` added
- `internal/domain/feature/opportunity_attack.go` — implemented; `ReactionSpec()` sets `Trigger: TriggerAfterMove`
- `internal/domain/state/actor_factory.go` — `NewOpportunityAttack()` granted to all actors

---

## Remaining Bugs

### Bug 1 — Snapshot crash after movement (`internal/game/snapshot.go`)

`make([]trace.Event, len(g.capture.Events))` pre-allocates a slice of N nil interface values, then the loop appends to the end — result is N nils followed by actual events. The client iterates `snap.LogEvents` and calls `e.Scope()` / `e.Kind()` on the nils, causing a nil pointer panic.

Fix: change to `make([]trace.Event, 0, len(g.capture.Events))` (length 0, capacity N).

```go
logs := make([]trace.Event, 0, len(g.capture.Events))
for _, e := range g.capture.Events {
    if e.SendToBridge() {
        logs = append(logs, e)
    }
}
```

### Bug 2 — `CanReact` fires when OA should be suppressed (`internal/domain/rules/rules.go`)

OA fires more often than expected — possibly on moves that don't leave melee reach, or when Gorwin has already used their reaction. The `CanReact` position check uses `ctx.InitiatorPos` (post-move, from world) and `ctx.InitiatorFromPos` (pre-move, from intent). Need to confirm via trace logging that positions are correctly populated at the point `CanReact` is evaluated. Candidate causes:
- `InitiatorFromPos` not propagating correctly through the intent chain
- `HasReaction(reactor)` always returning true (reaction budget not being spent)

Add trace logging to `CanReact` callers to verify positions and `ReactionUsed` state.

### Work Item 3 — Handle `EventReaction` in client (`internal/client/client.go`)

`client.Next()` only handles `EventSnapshot`. `EventReaction` handling, `React()`, and TUI prompting are not yet implemented.

Implement: handle `EventReaction` in `Next()`, expose reaction state on `Frame`, add a `React()` method. TUI must check `frame.ReactionPending` and send response.

```go
type Frame struct {
    ...
    ReactionPending bool
    ReactionOptions []game.ReactionOption
    ReactionTrigger types.ReactionTrigger
}

func (c *Client) Next() Frame {
    evt := <-c.evts
    switch e := evt.(type) {
    case game.EventSnapshot:
        c.applySnapshot(e.Snapshot)
    case game.EventReaction:
        c.applySnapshot(e.Snapshot)
        c.frame.ReactionPending = true
        c.frame.ReactionOptions = e.ReactionOptions
        c.frame.ReactionTrigger = e.Trigger
    }
    return c.frame
}

func (c *Client) React(featureID types.FeatureInstanceID) {
    c.cmds <- game.CommandIntent{
        ActorID: c.currentActor,
        Intent:  intent.IntentReact{FeatureInstanceID: featureID},
    }
    c.frame.ReactionPending = false
    c.frame.ReactionOptions = nil
}
```

---

## Files to Modify

1. `internal/game/snapshot.go` — fix nil slice in log event collection
2. `internal/domain/rules/rules.go` — investigate and fix `CanReact` over-triggering
3. `internal/client/client.go` — handle `EventReaction`; add `React()`; reaction fields on `Frame`
4. `internal/ui/tui/model.go` — prompt when `frame.ReactionPending`

---

## Verification

- `make build` — no compilation errors
- `make test` — existing tests pass
- Manual: player moves away from adjacent NPC → OA fires; player moves adjacent → no OA; player attacked → no OA prompt; NPC moves away from adjacent player → player prompted; Disengage → no OA
