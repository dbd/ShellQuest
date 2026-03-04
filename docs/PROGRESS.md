# Implementation Progress

Current build status: `go build ./...` passes.

---

## Done

### `internal/rand/`
- `rand.go` — `RNG` interface, `Standard` (stdlib PCG), `Fixed` (deterministic test values)

### `internal/trace/`
- `trace.go` — `Level`, `EventType`, `Event` interface, `EventRaw`, `Sink` interface, scope/event name constants
- `sinks.go` — `NopSink`, `CaptureSink`, `FileSink`, `RingBufferSink`, `MultiSink`, `spanSink`

### `internal/domain/types/`
Full D&D type system. All stdlib-only.
- `ids.go` — `ActorID`, `FeatureInstanceID`, `ClassInstanceID`, `SpellID`; atomic counter generators
- `stats.go` — `Stat` enum, `Stats` struct, `Get(Stat)`
- `action.go` — `ActionType`, `ActionCost`
- `combat.go` — `DamageType` (12 types), `WeaponSkill`, `AttackType`
- `tags.go` — `Tag` interface, `Tags` map
- `effect.go` — `EffectType` (15 conditions), `Effect` struct, `Effect.Tick() bool`
- `duration.go` — `Duration` enum, `Tick` counter, `Duration.Ticks()`
- `distance.go` — `DistanceFeet`, `DistanceTiles`, converters, `TileSize = 5`
- `pos.go` — `Pos`, `Adjacent8`, `Adjacent4`, `IsAdjacent8`
- `faction.go` — `FactionID`, `Allegiance`
- `interfaces.go` — `ActorIdentity`, `Attacker`, `Defender`, `Progressor`, `AttackerProgressor`
- `feature_key.go` — `FeatureKey` + 100+ class feature constants
- `class_key.go` — `ClassKey` + 12 class constants
- `spell_key.go` — `SpellKey` + 200+ spell constants
- `spells.go` — `SpellSlotTable`, `SpellSlotState`, `CasterProgression`, `SpellcastingProfile`

### `internal/domain/dice/`
- `die.go` — `Die` type, D4–D100 constants, local `RNG` interface, `Die.Roll()`, `Die.RollN()`, `RepeatDie()`

### `internal/domain/hooks/`
- `rng.go` — local `RNG` interface (`Roll(sides int) int`); no import of `internal/rand`
- `interfaces.go` — all hook interfaces: `BeforeAction`, `AfterAction`, `ModifyTurnBudget`, `BeforeAttack`, `OnHit`, `BeforeDamage`, `AfterDamage`, `ModifyDamage`, `OnTurnStart`, `OnTurnEnd`, `OnRest`, `OnKill`, `BeforeTarget`, `Activatable`
- `ctx.go` — `ActionCtx`, `AttackCtx`, `DamageCtx`, `TurnCtx`, `RestCtx`, `KillCtx`, `TargetCtx`, `ActivationCtx`, `ActivationSpec`, `ActivationResult`
- `constructors.go` — `NewActionCtx`, `NewAttackCtx`, `NewDamageCtx`, `NewDamageCtxFromAttack`, `NewTurnCtx`, `NewRestCtx`, `NewKillCtx`

### `internal/domain/effect/`
- `manager.go` — `Manager` with full lifecycle: `Add` (handles concentration eviction), `Remove`, `RemoveByIndex`, `RemoveByFeatureSource`, `RemoveByActorSource`, `RemoveConcentration`, `Has`, `Get`, `GetAll`, `All`, `Count`, `Tick() []types.Effect`, `IsConcentrating`, `Extend`

### `internal/domain/feature/`
- `feature.go` — `Feature` interface: `Type() FeatureKey`, `ID() FeatureInstanceID`, `Name() string`, `Priority() int`
- `manager.go` — `Manager` with pre-indexed hook caches (`BeforeAttack`, `OnHit`, `ModifyDamage`, etc.), `Add`, `Remove`, `Rebuild`, `Has`

### `internal/domain/events/`
All events implement `EventKind() string`.
- `event.go` — `Event` interface
- `combat.go` — `DamageDealt`, `ActorDied`, `HitPointsChanged`
- `effects.go` — `EffectApplied`, `EffectExpired`
- `feature.go` — `FeatureGranted`, `FeatureRemoved`
- `turn.go` — `TurnStarted`, `TurnEnded`, `TurnBudgetSpent`

### `internal/domain/state/`
- `state.go` — `State { Actors map[ActorID]*Actor }`, `Actor(id) (*Actor, bool)`
- `factory.go` — `Factory` struct (empty; hooks for future registries)
- `state_factory.go` — `Factory.NewState(StateConfig) (*State, error)`; `StateConfig` empty (stub for save/load)
- `actor.go` — `Actor` struct; exported read methods: `ID`, `HP`, `MaxHP`, `IsDead`, `HasFeature`, `HasEffect`, `Features() feature.Manager`, `Effects() effect.Manager`; **unexported** mutation methods: `applyDamage`, `addFeature`, `removeFeature`, `addEffect`, `removeEffect`, `tickEffects`
- `actor_factory.go` — `ActorConfig`, `Factory.NewActor(ActorConfig) (*Actor, error)`
- `class.go` — `ClassProgress { Class ClassKey; Level int }`
- `reduce.go` — `Reduce(s *State, e events.Event)` dispatch; `actorFor` nil-guard helper
- `reduce_combat.go` — `reduceDamageDealt` → `applyDamage`; `reduceActorDied`, `reduceHitPointsChanged` no-ops
- `reduce_effect.go` — `reduceEffectApplied` → `addEffect`; `reduceEffectExpired` → `removeEffect`
- `reduce_feature.go` — `reduceFeatureRemoved` → `removeFeature`; `reduceFeatureGranted` TODO
- `reduce_turn.go` — all three stubs (needs Actor action budget fields)

---

## Skeleton / Blocked

| Item | Blocked By |
|------|-----------|
| `state.reduceFeatureGranted` | Feature registry (construct feature from `FeatureKey`) |
| `state.reduceTurnStarted/Ended/BudgetSpent` | Actor action budget fields not yet on `Actor` |
| `feature` builtins | `feature.Feature` interface exists; no concrete implementations yet |
| `effect` builtins | `effect.Manager` exists; no concrete `types.Effect` subtype implementations |
| `state.Factory` registry fields | Species + feature registries |

---

## Not Started

- `internal/domain/intent/` — intent structs (AttackIntent, CastSpellIntent, etc.)
- `internal/domain/specs/` — spell/item/feature/effect/species/class specs
- `internal/domain/registry/` — spec registries
- `internal/domain/rules/` — derived queries (AC, attack bonus, advantage, etc.)
- `internal/domain/targeting/` — TargetMode, TargetSpec, Filter
- `internal/domain/resolve/` — resolver pipeline (the main integration point)
- `internal/domain/progression/` — chargen, level-up, grants
- `internal/controller/` — turn loop, event application, RNG injection
- `internal/adapters/` — UI, save/load, net

---

## Next Up

**Resolve pipeline skeleton** — `AttackIntent` as the first full verb:
1. `internal/domain/intent/` — `AttackIntent` struct
2. `internal/domain/resolve/` — pipeline stub that reads `AttackIntent`, calls hook phases, emits `DamageDealt`
3. Wire `resolve → []events.Event → state.Reduce`

This will be the first end-to-end path through the architecture.
