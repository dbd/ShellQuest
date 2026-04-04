# Plan: Dispatch OnTurnEnd Hooks and Wire Raging Dispel

## Context
`Raging.Dispel()` exists and checks whether the actor attacked or was attacked this turn, but `OnTurnEnd` is never dispatched and `Dispel` is never checked. Without this, Rage never ends. This wires the full lifecycle: turn ends → `dispatchTurnEnd` fires OnTurnEnd hooks + checks Dispel hooks → expired Raging generates a single `ExpireEffect{TargetFeatureInstanceID}` → reducer removes both the effect and the spawned feature atomically.

---

## Design Decisions (resolved)

- `ExpireEffect` gains `TargetFeatureInstanceID` — when non-zero, reducer finds and removes the effect by its spawned feature's ID plus removes the feature itself. When zero, existing `EffectType`-based path unchanged (Charmed, Blinded, etc. unaffected).
- No new `EffectInstanceID` type needed — `types.Effect.FeatureInstanceID` already links effect to spawned feature.
- `DispelResult` unchanged — `InstanceID` is already the spawned feature's ID.
- `Dispel` hooks pre-indexed in feature.Manager (consistent with all other hooks).
- `dispatchTurnEnd` emits **one** `ExpireEffect` event; reducer owns both cleanups.
- OnTurnEnd hook errors: log to sink, continue.
- `featureeffects.RegisterAll` added to `NewFactory` — production gap, not test-only.
- Test lives in `reduce_effect_test.go` only (unit test, `package state` has direct access to actor internals).

---

## Files to Change

### 1. `internal/domain/events/effects.go` # DONE
Add field to `ExpireEffect`:
```go
type ExpireEffect struct {
    TargetID                types.ActorID
    SourceActorID           types.ActorID
    SourceFeatureID         types.FeatureInstanceID
    EffectType              types.EffectType
    TargetFeatureInstanceID types.FeatureInstanceID // new: expire effect by spawned feature ID
}
```

### 2. `internal/domain/state/reduce_effect.go` # DONE
Update `reduceExpireEffect` to handle both paths:
```go
func reduceExpireEffect(s *State, ev events.ExpireEffect) {
    a := actorFor(s, ev.TargetID)
    if a == nil {
        return
    }
    if ev.TargetFeatureInstanceID != types.InvalidFeatureInstanceID {
        for i, eff := range a.effects.All() {
            if eff.FeatureInstanceID == ev.TargetFeatureInstanceID {
                a.effects.RemoveByIndex(i)
                a.removeFeature(ev.TargetFeatureInstanceID)
                break
            }
        }
    } else {
        a.removeEffect(ev.EffectType)
    }
}
```
No new methods on `effect.Manager` — `All()` and `RemoveByIndex()` already on the interface; both files are `package state` so `a.effects` is accessible.

### 3. `internal/domain/feature/manager.go` # DONE
- Add `Dispel []hooks.Dispel` field to `manager` struct
- Clear in `Rebuild()`: `m.Dispel = m.Dispel[:0]`
- Index in `Rebuild()` loop: `if h, ok := f.(hooks.Dispel); ok { m.Dispel = append(m.Dispel, h) }`
- Add to `Manager` interface: `DispelHooks() []hooks.Dispel`
- Add impl: `func (m *manager) DispelHooks() []hooks.Dispel { return m.Dispel }`

### 4. `internal/domain/state/actor.go` # DONE
Add delegation:
```go
func (a *Actor) DispelHooks() []hooks.Dispel { return a.features.DispelHooks() }
```

### 5. `internal/testutil/managers.go` # DONE
Mirror in `MockFeatureManager`:
- Add `dispel []hooks.Dispel` field
- In `Add()`: `if h, ok := v.(hooks.Dispel); ok { m.dispel = append(m.dispel, h) }`
- Add: `func (m *MockFeatureManager) DispelHooks() []hooks.Dispel { return m.dispel }`

### 6. `internal/domain/state/factory.go` # DONE
Add `featureeffects.RegisterAll` inside the `if fr == nil` block (after existing registrations):
```go
import featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"

er = featureeffects.RegisterAll(f.FeatureRegistry)
if er != nil {
    err = utils.WrapError(err, er)
}
```
No import cycle: `feature/effects` imports only `hooks` and `types`.

### 7. `internal/domain/resolve/resolve.go` # DONE
Add `TurnEnder` interface and `TurnEnderLookup` to `Ctx`:
```go
type TurnEnder interface {
    hooks.TurnActor // ID(), BaseMove()
    OnTurnEndHooks() []hooks.OnTurnEnd
    DispelHooks() []hooks.Dispel
}
```
Add to `Ctx`:
```go
TurnEnderLookup func(id types.ActorID) (TurnEnder, bool)
```

### 8. `internal/game/game.go` # DONE
Wire the lookup (Actor already satisfies `TurnEnder` once `DispelHooks()` is added):
```go
func (g *Game) TurnEnderLookup(id types.ActorID) (resolve.TurnEnder, bool) {
    a, ok := g.state.Actors[id]
    return a, ok
}
```
Add `TurnEnderLookup: g.TurnEnderLookup` to `resolveCtx()`.

### 9. `internal/domain/resolve/turn.go` # Done
`ResolveEndTurnIntent` looks up the actor as `TurnEnder`, calls OnTurnEnd hooks (log errors, continue), checks Dispel hooks, and appends `ExpireEffect{TargetFeatureInstanceID}` for each non-zero dispel result:
```go
func ResolveEndTurnIntent(ctx Ctx, i intent.IntentEndTurn) ([]events.Event, error) {
    evts := []events.Event{
        events.TurnEnded{ActorID: i.TargetActorID},
        events.TickEffects{ActorID: i.TargetActorID},
    }
    actor, ok := ctx.TurnEnderLookup(i.TargetActorID)
    if !ok {
        return evts, nil
    }
    tctx := &hooks.TurnCtx{Actor: actor}
    for _, h := range actor.OnTurnEndHooks() {
        if err := h.OnTurnEnd(tctx); err != nil {
            ctx.Sink.Emit(trace.ErrorEvent("OnTurnEnd hook error", err))
        }
    }
    for _, h := range actor.DispelHooks() {
        result := h.Dispel()
        if result.InstanceID == types.InvalidFeatureInstanceID {
            continue
        }
        evts = append(evts, events.ExpireEffect{
            TargetID:                i.TargetActorID,
            TargetFeatureInstanceID: result.InstanceID,
        })
    }
    return evts, nil
}
```

No changes to `server.go` — `runCombatTurn`/`runExplorationTurn` are unchanged.

### 8. `internal/domain/state/reduce_effect_test.go`
Add test using the existing `newStateWithRaging` helper and `a.Features()` / `a.HasEffect()` pattern:
```go
func TestReduceExpireEffect_ByFeatureInstanceID_RemovesEffectAndFeature(t *testing.T) {
    actorID := types.ActorID(1)
    s := newStateWithRaging(t, actorID)

    a, _ := s.Actor(actorID)
    var ragingID types.FeatureInstanceID
    for _, feat := range a.Features() {
        if feat.Type() == types.FeatureRaging {
            ragingID = feat.ID()
            break
        }
    }
    if ragingID == types.InvalidFeatureInstanceID {
        t.Fatal("expected FeatureRaging before expire")
    }

    Reduce(s, events.ExpireEffect{TargetID: actorID, TargetFeatureInstanceID: ragingID})

    a, _ = s.Actor(actorID)
    if a.HasEffect(types.EffectRaging) {
        t.Error("expected EffectRaging removed")
    }
    for _, feat := range a.Features() {
        if feat.Type() == types.FeatureRaging {
            t.Error("expected FeatureRaging removed")
        }
    }
}
```

---

### 10. Wire `Attacked/Targeted/Moved` into `IntentEndTurn`

`ResolveEndTurnIntent` builds a `TurnCtx` from `IntentEndTurn.Attacked/Targeted/Moved`, but nothing populates those fields yet. Two sub-tasks:

**a) `Attacked` and `Moved` from `TurnBudget`**

`TurnBudget` already tracks `AttacksUsed` and `MovementUsed`. `TurnEnder` should expose `TurnBudget() types.TurnBudget` so the resolver can read it directly, removing any need for the server or client to manually populate `IntentEndTurn.Attacked/Moved`. Alternatively, the server enriches the intent before routing — either approach works, but resolver-reads-budget is cleaner.

**b) `WasTargeted` — not tracked yet**

Add `WasTargeted bool` to `TurnBudget`. Set it to `true` in a reducer when an `events.Attack` targets this actor as defender. Reset naturally at turn start along with the rest of `TurnBudget` (already zeroed in `reduceTurnStarted`). `Targeted` in `IntentEndTurn` is then populated the same way as `Attacked`.

This is a prerequisite for Rage's Dispel logic to correctly allow rage to persist when the actor was attacked.

---

## Verification
```
make test
make lint
```

End-to-end: barbarian activates Rage, ends turn without attacking → EffectRaging and FeatureRaging both absent from actor state after `AdvanceTurn`.
