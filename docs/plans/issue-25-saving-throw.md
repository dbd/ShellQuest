# Issue 25: Saving Throw Infrastructure

## Context

The auto-generated issue proposed `resolve.ResolveSave(ctx, actorID, stat, DC) (bool, []events.Event)`. This is wrong on two counts:
1. Returning `bool` alongside `[]events.Event` violates the event-sourced discipline — `SaveResult.Success` is the authoritative result
2. A saving throw is not a resolver at all — it has no action economy, doesn't consume a turn budget, and doesn't stand alone as an intent. It's a pure rules computation used as a building block inside spell and environmental trap resolvers.

The correct approach: a `rules` helper for the bonus, a new domain event for recording the outcome, and proficiency bools added directly to `types.Stats`.

## Changes

### 1. `internal/domain/types/stats.go`

Add saving throw proficiency bools to the existing `Stats` struct (mirrors a D&D paper character sheet — score and proficiency checkbox side by side):

```go
type Stats struct {
    Str int
    Dex int
    Con int
    Int int
    Wis int
    Cha int
    StrProf bool
    DexProf bool
    ConProf bool
    IntProf bool
    WisProf bool
    ChaProf bool
}
```

Add `IsProficient` method parallel to `Modifier`:

```go
func (s Stats) IsProficient(stat Stat) bool {
    switch stat {
    case Strength:     return s.StrProf
    case Dexterity:    return s.DexProf
    case Constitution: return s.ConProf
    case Intelligence: return s.IntProf
    case Wisdom:       return s.WisProf
    case Charisma:     return s.ChaProf
    default:           return false
    }
}
```

### 2. `internal/domain/rules/rules.go`

Add `SavingThrowBonus` using the existing `Stater` interface (already has `Stats()` and `ProficiencyBonus()`):

```go
func SavingThrowBonus(actor Stater, stat types.Stat) int {
    bonus := actor.Stats().Modifier(stat)
    if actor.Stats().IsProficient(stat) {
        bonus += actor.ProficiencyBonus()
    }
    return bonus
}
```

No RNG — mirrors `AttackBonus` exactly.

### 3. `internal/domain/events/` — new `SaveResult` event

Add to the appropriate events file:

```go
type SaveResult struct {
    ActorID types.ActorID
    Stat    types.Stat
    DC      int
    Roll    int
    Total   int
    Success bool
}
```

No reducer needed yet — event is unused until spell resolvers are wired.

## Call Site Pattern

Calling resolvers (e.g. future `ResolveSpell`) will:

```go
roll := ctx.RNG.Intn(20) + 1
total := roll + rules.SavingThrowBonus(target, spell.SavingThrow.Stat)
success := total >= spell.SavingThrow.Difficulty
evts = append(evts, events.SaveResult{
    ActorID: targetID,
    Stat:    spell.SavingThrow.Stat,
    DC:      spell.SavingThrow.Difficulty,
    Roll:    roll,
    Total:   total,
    Success: success,
})
// branch on success to emit DealDamage / ApplyEffect etc.
```

## Critical Files

- `internal/domain/types/stats.go` — add prof bools + `IsProficient`
- `internal/domain/rules/rules.go` — add `SavingThrowBonus`
- `internal/domain/events/` — add `SaveResult` event type

## Verification

- `make test` passes with no regressions (Stats struct change is additive; zero values = not proficient)
- Unit tests for `rules.SavingThrowBonus`: no proficiency, with proficiency, each stat
- Unit tests for `Stats.IsProficient`: each stat true/false, unknown stat returns false
- Unit test for `Stats.Modifier` still passes (existing tests)
