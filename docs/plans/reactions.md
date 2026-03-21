# Plan: Reactions — OpportunityAttack Feature

## Context

The reaction pipeline is fully wired. This plan adds `OpportunityAttack` as the first concrete `Reaction` feature.

Per SRD 5.2.1: when a hostile creature voluntarily leaves your melee reach, you may use your reaction to make one melee weapon attack against it. Suppressed when the mover has the Disengaged effect.

---

## Completed

- `internal/domain/types/reaction.go` — `ReactionTrigger` constants including `TriggerAfterMove`
- `internal/domain/hooks/` — `Reaction` interface, `ReactionCtx`, `ReactionResult`, `ReactionSpec`
- `internal/domain/rules/rules.go` — `CanReact` with Disengaged check; renamed `Has*` functions
- `internal/domain/rules/rules_test.go` — updated to new names
- `internal/domain/feature/manager.go` — `ReactionHooks()`
- `internal/domain/intent/intents.go` — `IntentReact`
- `internal/domain/resolve/reaction.go` — `ResolveReactIntent`
- `internal/game/route.go` — `IntentReact` case
- `internal/game/command.go` — `ServerEvent` interface; `EventSnapshot`, `EventReaction`, `ReactionOption` as value types
- `internal/game/server.go` — `processEvents`, `reactionCtxFor`, `collectReactions`; player blocking read; `processEvents` error propagated

---

## Step 1 — Capture pre-move position in `events.Move`

**`internal/domain/events/move.go`**

Add `FromPos types.Pos`. Required for range checking: OA fires when the creature *leaves* reach, so we need the position before the move.

```go
type Move struct {
    TargetActorID types.ActorID
    FromPos       types.Pos
    TargetPos     types.Pos
}
```

**`internal/domain/resolve/move.go`**

`ResolveMoveIntent` already looks up `pos` (current = from). Set it on the event:

```go
evts = append(evts, events.Move{
    TargetActorID: intent.TargetActorID,
    FromPos:       pos,
    TargetPos:     intent.TargetPos,
})
```

---

## Step 2 — Thread `FromPos` through `ReactionCtx` and `IntentReact`

**`internal/domain/hooks/ctx.go`**

Add `InitiatorFromPos types.Pos` to `ReactionCtx`:

```go
type ReactionCtx struct {
    Trigger          types.ReactionTrigger
    ReactorActorID   types.ActorID
    InitiatorActorID types.ActorID
    InitiatorFromPos types.Pos // pre-move position for TriggerAfterMove
}
```

**`internal/game/server.go`** — `reactionCtxFor`

```go
case events.Move:
    return &hooks.ReactionCtx{
        Trigger:          types.TriggerAfterMove,
        InitiatorActorID: e.TargetActorID,
        InitiatorFromPos: e.FromPos,
    }
```

**`internal/domain/intent/intents.go`**

Add `InitiatorFromPos types.Pos` to `IntentReact`:

```go
type IntentReact struct {
    ReactorActorID   types.ActorID
    InitiatorActorID types.ActorID
    ReactorPos       types.Pos
    InitiatorPos     types.Pos
    InitiatorFromPos types.Pos
    Trigger          types.ReactionTrigger
    FeatureInstanceID types.FeatureInstanceID
}
```

**`internal/game/server.go`** — `collectReactions` AI case

Pass `InitiatorFromPos` when building `IntentReact`:

```go
ri = intent.IntentReact{
    ...
    InitiatorFromPos: rctx.InitiatorFromPos,
}
```

---

## Step 3 — Threat-range check in `CanReact`

### Add `ChebyshevDist` to `types.Pos`

**`internal/domain/types/pos.go`**

```go
// ChebyshevDist returns the Chebyshev distance in tiles between two positions.
func (p Pos) ChebyshevDist(q Pos) int {
    dx := p.X - q.X
    if dx < 0 { dx = -dx }
    dy := p.Y - q.Y
    if dy < 0 { dy = -dy }
    if dx > dy { return dx }
    return dy
}
```

### Populate `Range` in `ResolveReactIntent`

**`internal/domain/resolve/reaction.go`**

For `TriggerAfterMove`, use `InitiatorFromPos` as `AttackerPos` and look up reactor's weapon reach via `CombatantLookup`. Default reach is 5 feet (unarmed/no weapon).

```go
attackerPos := apos
reach := types.DistanceFeet(5)
if i.Trigger == types.TriggerAfterMove {
    attackerPos = i.InitiatorFromPos
    if c, ok := ctx.CombatantLookup(i.ReactorActorID); ok {
        if w := c.EquippedWeapon(); w != nil {
            reach = w.Spec().Reach
        }
    }
}
rctx := rules.ReactionCtx{
    Trigger:     i.Trigger,
    AttackerPos: attackerPos,
    ReactorPos:  rpos,
    Range:       reach,
}
```

### Range check in `CanReact`

**`internal/domain/rules/rules.go`**

```go
case types.TriggerAfterMove:
    if attacker.HasEffect(types.EffectDisengaged) {
        return false
    }
    if ctx.Range > 0 {
        dist := ctx.AttackerPos.ChebyshevDist(ctx.ReactorPos)
        if types.DistanceFeet(dist*5) > ctx.Range {
            return false
        }
    }
```

---

## Step 4 — `OpportunityAttack` feature

**`internal/domain/types/feature_key.go`**

```go
FeatureOpportunityAttack FeatureKey = "feature.opportunity_attack"
```

**`internal/domain/feature/opportunity_attack.go`** — new file

Implements `hooks.Reaction`. Returns an `IntentAttack` (reactor attacks initiator). `ResolveReactIntent` already sets `Cost = CostReaction`.

```go
type OpportunityAttack struct {
    id    types.FeatureInstanceID
    owner types.ActorID
}

func (f *OpportunityAttack) ID() types.FeatureInstanceID { return f.id }

func (f *OpportunityAttack) ReactionSpec() hooks.ReactionSpec {
    return hooks.ReactionSpec{
        FeatureInstanceID: f.id,
        Name:              "Opportunity Attack",
        Description:       "Make one melee weapon attack against a creature that leaves your reach.",
    }
}

func (f *OpportunityAttack) React(ctx *hooks.ReactionCtx) (hooks.ReactionResult, error) {
    if ctx.Trigger != types.TriggerAfterMove {
        return hooks.ReactionResult{Cancel: true}, nil
    }
    return hooks.ReactionResult{
        AttackIntent: []intent.IntentAttack{{
            AttackerID: ctx.ReactorActorID,
            DefenderID: ctx.InitiatorActorID,
        }},
    }, nil
}
```

---

## Step 5 — Grant feature to all actors

`FeatureOpportunityAttack` is a universal combat rule. Grant it to all actors at initialization (wherever melee actors are constructed, add the feature to their `FeatureSet`).

---

## Files to Modify

1. `internal/domain/events/move.go` — add `FromPos`
2. `internal/domain/resolve/move.go` — set `FromPos` on emitted Move event
3. `internal/domain/hooks/ctx.go` — add `InitiatorFromPos` to `ReactionCtx`
4. `internal/domain/intent/intents.go` — add `InitiatorFromPos` to `IntentReact`
5. `internal/game/server.go` — `reactionCtxFor` + `collectReactions`
6. `internal/domain/types/pos.go` — add `ChebyshevDist`
7. `internal/domain/types/feature_key.go` — add `FeatureOpportunityAttack`
8. `internal/domain/resolve/reaction.go` — populate `Range` and use `InitiatorFromPos`
9. `internal/domain/rules/rules.go` — range check in `CanReact`
10. `internal/domain/feature/opportunity_attack.go` — NEW
11. Actor initialization — grant `FeatureOpportunityAttack` to all actors

---

## Verification

- `make build` — no compilation errors
- `make test` — existing tests pass
- Manual: move an actor adjacent to a hostile → OA fires; move with Disengage → no OA; move from non-adjacent tile → no OA
