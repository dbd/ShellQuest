# Plan: Reactions

## Context

The server loop currently applies all events from a resolved intent as a single batch. Reactions need to fire mid-batch: after each event that opens a reaction window, the server iterates actors and calls a resolver. The resolver — not the server — owns all the logic: iterating reactor hooks, calling `React`, validating with `rules.CanReact`, and translating results into events. Valid reaction events are inserted at the front of the queue. Player-controlled actors are prompted via the existing `ServerEvent`/`s.intents` channel mechanism.

---

## Step 1: `ReactionTrigger` type — `internal/domain/types/`

Add to the appropriate file in `internal/domain/types/` (e.g., `combat.go`):

```go
type ReactionTrigger string

const (
    TriggerAfterAttack ReactionTrigger = "after_attack"
    TriggerAfterDamage ReactionTrigger = "after_damage"
    TriggerAfterMove   ReactionTrigger = "after_move"
)
```

---

## Step 2: `Reactor` hook interface — `internal/domain/hooks/`

**`interfaces.go`** — add:

```go
type Reactor interface {
    Feature
    ReactorSpec() ReactorSpec       // static discovery — name, description, key; no ctx needed
    React(ctx *ReactionCtx) (ReactionResult, error)
}
```

`ReactorSpec` mirrors `ActivationSpec` on `Activatable` — lets the server enumerate available reactions to present to the player without calling `React` first.

**`ctx.go`** — add `ReactionCtx`, `ReactionResult`, `ReactorSpec`:

```go
type ReactorSpec struct {
    Key         types.FeatureInstanceID
    Name        string
    Description string
    Tags        types.Tags
}

// ReactionCtx carries pre-computed values only — hooks never look up actor state.
type ReactionCtx struct {
    Trigger  types.ReactionTrigger
    SourceID types.ActorID
    TargetID types.ActorID
}

// ReactionResult mirrors ActivationResult — features emit intents, engine routes them.
type ReactionResult struct {
    ApplyEffects       []intent.IntentEffect
    DirectDamage       []intent.IntentDamage
    CapabilitiesIntent []intent.IntentCapabilities
    FeatureGrantIntent []intent.IntentFeatureGrant
    Log                []string
    Cost               types.ActionCost
    Cancel             bool
    CancelReason       string
}
```

---

## Step 3: Update `rules.CanReact` — `internal/domain/rules/rules.go`

`rules` defines its own interfaces and context — no import of `hooks`. Add:

```go
// ReactionTarget is the actor being reacted to (e.g. the mover for opportunity attacks).
type ReactionTarget interface {
    Effects() types.EffectSet // for checking Disengage, etc.
}

// ReactionCtx carries pre-computed spatial and contextual values for validation.
type ReactionCtx struct {
    ReactorPos types.Pos
    TargetPos  types.Pos
    Range      types.DistanceFeet // 0 = melee/adjacent
}

// CanReact validates budget and contextual constraints.
func CanReact(actor TurnActor, target ReactionTarget, ctx ReactionCtx) bool {
    if actor.TurnBudget().ReactionUsed {
        return false
    }
    // check target effects (e.g. Disengage prevents opportunity attacks)
    // check range using ctx.ReactorPos, ctx.TargetPos, ctx.Range
    return true
}
```

`rules` imports only `types` — no new dependencies.

---

## Step 4: Pre-index `ReactorHooks` in feature manager

**`internal/domain/feature/manager.go`**:

- Add to `Manager` interface: `ReactorHooks() []hooks.Reactor`
- Add field to `manager` struct: `Reactors []hooks.Reactor`
- Clear and rebuild in `Rebuild()`:
  ```go
  if h, ok := f.(hooks.Reactor); ok {
      m.Reactors = append(m.Reactors, h)
  }
  ```
- Add accessor: `func (m *manager) ReactorHooks() []hooks.Reactor { return m.Reactors }`

---

## Step 5: `IntentReact` — `internal/domain/intent/intents.go`

```go
type IntentReact struct {
    ActorID           types.ActorID
    Trigger           types.ReactionTrigger
    SourceID          types.ActorID
    TargetID          types.ActorID
    FeatureInstanceID types.FeatureInstanceID // set by player; zero = AI iterates all hooks
}
```

---

## Step 6: `ResolveReaction` — `internal/domain/resolve/reaction.go`

Same signature pattern as all other resolvers. Builds `hooks.ReactionCtx` internally from the intent.

```go
func ResolveReaction(ctx Ctx, i intent.IntentReact) ([]events.Event, error) {
    actor, ok := ctx.CombatantLookup(i.ActorID)
    if !ok {
        return nil, fmt.Errorf("actor %d not found", i.ActorID)
    }
    target, ok := ctx.CombatantLookup(i.TargetID)
    if !ok {
        return nil, fmt.Errorf("target %d not found", i.TargetID)
    }

    rctx := &hooks.ReactionCtx{
        Trigger:  i.Trigger,
        SourceID: i.SourceID,
        TargetID: i.TargetID,
    }

    reactorPos, _ := ctx.ActorPosLookup(i.ActorID)
    targetPos, _ := ctx.ActorPosLookup(i.TargetID)
    rulesCtx := rules.ReactionCtx{ReactorPos: reactorPos, TargetPos: targetPos}

    var evts []events.Event
    for _, h := range actor.ReactorHooks() {
        // if player specified a feature, skip all others
        if i.FeatureInstanceID != 0 && h.ID() != i.FeatureInstanceID {
            continue
        }
        result, err := h.React(rctx)
        if err != nil {
            return nil, err
        }
        if result.Cancel {
            continue
        }
        if !rules.CanReact(actor, target, rulesCtx) {
            continue
        }
        if result.Cost > 0 {
            evts = append(evts, events.TurnBudgetSpent{ActorID: i.ActorID, Cost: result.Cost})
        }
        for _, eff := range result.ApplyEffects {
            evts = append(evts, events.ApplyEffect{
                TargetID:      eff.TargetActorID,
                SourceActorID: i.ActorID,
                EffectType:    eff.EffectType,
            })
        }
        // translate remaining result fields to events (DirectDamage, etc.)
    }
    return evts, nil
}
```

The `Combatant` interface in `resolve.go` needs `ReactorHooks() []hooks.Reactor` added.

---

## Step 7: Rewrite event processing — `internal/game/server.go`

Replace `s.game.Apply(evts)` in `runCombatTurn` with `s.processEvents(evts)`.

**`processEvents`**

```
stack := evts
for len(stack) > 0:
    ev, stack = stack[0], stack[1:]
    s.game.Apply([]events.Event{ev})
    if rctx := reactionCtxFor(ev); rctx != nil:
        reactions, err := s.collectReactions(rctx)
        if err != nil: return err
        stack = append(reactions, stack...)
return nil
```

**`reactionCtxFor(ev events.Event) *hooks.ReactionCtx`**

```go
func reactionCtxFor(ev events.Event) *hooks.ReactionCtx {
    switch e := ev.(type) {
    case events.Attack:
        return &hooks.ReactionCtx{Trigger: types.TriggerAfterAttack, SourceID: e.AttackerID, TargetID: e.DefenderID}
    case events.DealDamage:
        return &hooks.ReactionCtx{Trigger: types.TriggerAfterDamage, SourceID: e.AttackerID, TargetID: e.DefenderID}
    case events.Move:
        return &hooks.ReactionCtx{Trigger: types.TriggerAfterMove, SourceID: e.TargetActorID}
    }
    return nil
}
```

**`collectReactions`** — type-switch on controller, same pattern as `runCombatTurn`:

```
var result []events.Event
for _, actorID := range s.game.combat.order:
    actor, ok := s.game.state.Actor(actorID)
    if !ok: continue
    var available []hooks.ReactorSpec
    for _, h := range actor.Features().ReactorHooks():
        available = append(available, h.ReactorSpec())
    if len(available) == 0: continue

    ctrl := s.game.controllers[actorID]
    var ri intent.Intent
    switch ctrl.(type):
    case *controller.PlayerController:
        s.snapshot()
        s.events <- ServerEvent{Snapshot: s.snap, ReactionPrompt: &ReactionPrompt{
            ActorID: actorID, Trigger: rctx.Trigger, Available: available,
        }}
        cmd := <-s.intents  // IntentReact{FeatureInstanceID: chosen} or nil to decline
        ri = cmd.Intent
    case *controller.AIController:
        ri = intent.IntentReact{
            ActorID: actorID, Trigger: rctx.Trigger,
            SourceID: rctx.SourceID, TargetID: rctx.TargetID,
        }

    if ri == nil: continue
    evts, err := s.game.Route(ri)
    if err != nil: continue  // non-fatal
    result = append(result, evts...)
return result, nil
```

Add `ReactionPrompt` struct and field to `ServerEvent`:

```go
type ReactionPrompt struct {
    ActorID   types.ActorID
    Trigger   types.ReactionTrigger
    Available []hooks.ReactorSpec
}
```

`runExplorationTurn` keeps its existing batch `Apply`.

---

## Design Decisions

**Game logic lives in `resolve`**: `ResolveReaction` owns hook iteration, validation, and event translation. The server only orchestrates the stack and delegates.

**Mirrors `Activatable`/`ResolveActivateIntent`**: `React` expresses intent; `rules.CanReact` validates it. `rules` defines its own interfaces and `ReactionCtx` — no import of `hooks`.

**Player prompt reuses existing channel**: same `s.intents` channel and `CommandIntent` used for normal turns. `ServerEvent` gains an optional `ReactionPrompt` field the client acts on.

**`ReactionCtx` carries trigger and actor IDs only**: no speculative fields for features that don't exist yet.

**Budget consumed via result**: `ReactionResult.Cost = CostReaction` → `TurnBudgetSpent` reduced before next actor is processed.

**Initiative order**: `combat.order` iterated by server; per-actor logic in resolver.

---

## Files to Modify

1. `internal/domain/types/` — `ReactionTrigger` type + constants
2. `internal/domain/hooks/interfaces.go` — `Reactor` interface
3. `internal/domain/hooks/ctx.go` — `ReactionCtx`, `ReactionResult`, `ReactorSpec`
4. `internal/domain/rules/rules.go` — `ReactionCtx`, `ReactionTarget` interface, updated `CanReact`; no new imports
5. `internal/domain/feature/manager.go` — `ReactorHooks()` on interface + manager + Rebuild
6. `internal/domain/intent/intents.go` — add `IntentReact`
7. `internal/domain/resolve/reaction.go` — new `ResolveReaction(ctx Ctx, i intent.IntentReact)`
8. `internal/domain/resolve/resolve.go` — add `ReactorHooks` to `Combatant` interface; add `IntentReact` case to router
9. `internal/game/` — `processEvents`, `reactionCtxFor`, `collectReactions`; `ReactionPrompt` on `ServerEvent`

---

## Verification

- `make build` — compiles cleanly; no controller interface changes required
- `make test` — existing tests pass; `processEvents` is a drop-in for the old batch `Apply` when no events produce a reaction context
