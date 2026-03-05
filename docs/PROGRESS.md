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
- `interfaces.go` — `ActorIdentity`, `Combatant` (read-only: `ID`, `AC`, `IsDead`, `ClassLevel`, `Stats`, `Modifier`), `Progressor`, `AttackerProgressor`
- `feature_key.go` — `FeatureKey` + 100+ class feature constants
- `class_key.go` — `ClassKey` + 12 class constants
- `spell_key.go` — `SpellKey` + 200+ spell constants
- `spells.go` — `SpellSlotTable`, `SpellSlotState`, `CasterProgression`, `SpellcastingProfile`

### `internal/domain/dice/`
- `die.go` — `Die` type, D4–D100 constants, local `RNG` interface, `Die.Roll()`, `Die.RollN()`, `RepeatDie()`

### `internal/domain/hooks/`
- `rng.go` — local `RNG` interface (`Roll(sides int) int`)
- `roll.go` — `RollCtx` interface (satisfied by `*roll.Context`), `RollResult` interface (satisfied by `*roll.Result`), `BeforeRoll`, `ModifyRoll`, `AfterRoll` hook interfaces
- `interfaces.go` — `BeforeAction`, `AfterAction`, `ModifyTurnBudget`, `BeforeAttack`, `OnHit`, `BeforeDamage`, `AfterDamage`, `ModifyDamage`, `OnTurnStart`, `OnTurnEnd`, `OnRest`, `OnKill`, `BeforeTarget`, `Activatable`
- `ctx.go` — `ActionCtx`, `AttackCtx`, `DamageCtx`, `TurnCtx`, `RestCtx`, `KillCtx`, `TargetCtx`, `ActivationCtx`, `ActivationSpec`, `ActivationResult`
- `constructors.go` — `NewActionCtx`, `NewAttackCtx`, `NewDamageCtx`, `NewDamageCtxFromAttack`, `NewTurnCtx`, `NewRestCtx`, `NewKillCtx`

### `internal/domain/roll/`
- `roll.go` — `Roller` interface (`ID()` only), `Rng`, `Type` enum, `Result` struct (with `TotalRoll/IsNatural20/IsNatural1` satisfying `hooks.RollResult`), `Decider`/`AutoDecider`, `Context` struct (with `SetAdvantage/SetDisadvantage/AddFlatBonus/SetForceReroll/GetRawRoll/IsCancelled` satisfying `hooks.RollCtx`), `ExecuteD20` (pure dice math — no hook dispatch; caller dispatches `hooks.BeforeRoll/ModifyRoll/AfterRoll` externally)

### `internal/domain/effect/`
- `manager.go` — `Manager` with full lifecycle: `Add` (handles concentration eviction), `Remove`, `RemoveByIndex`, `RemoveByFeatureSource`, `RemoveByActorSource`, `RemoveConcentration`, `Has`, `Get`, `GetAll`, `All`, `Count`, `Tick() []types.Effect`, `IsConcentrating`, `Extend`

### `internal/domain/feature/`
- `feature.go` — `Feature` interface: `Type() FeatureKey`, `ID() FeatureInstanceID`, `Name() string`, `Priority() int`
- `manager.go` — `Manager` with pre-indexed hook caches (`BeforeAttack`, `OnHit`, `ModifyDamage`, etc.), `Add`, `Remove`, `Rebuild`, `Has`

### `internal/domain/events/`
All events implement `EventKind() string`.
- `event.go` — `Event` interface
- `combat.go` — `Attack`, `DamageDealt`, `HitPointsChanged`
- `effects.go` — `EffectApplied`, `EffectExpired`
- `feature.go` — `FeatureGranted`, `FeatureRemoved`
- `turn.go` — `TurnStarted`, `TurnEnded`, `TurnBudgetSpent`

### `internal/domain/intent/`
- `intents.go` — `IntentAttack` (`AttackerID`, `DefenderID`), `IntentEffect`, `IntentDamage`, `IntentCapabilities`, `IntentFeatureGrant`

### `internal/domain/resolve/`
- `resolve.go` — `RNG` interface, `Combatant` interface (`types.Combatant + Features() feature.Manager`), `Ctx` (`RNG`, `Sink`, `ActorLookup func(ActorID) (Combatant, bool)`)
- `attack.go` — `ResolveAttackIntent`: looks up attacker/defender via `ActorLookup`, dispatches `BeforeAttack` hooks, executes d20 via `roll.ExecuteD20`, dispatches `OnHit` hooks; returns `[]events.Event` (currently `nil` — event emission TODO)

### `internal/domain/state/`
- `state.go` — `State { Actors map[ActorID]*Actor }`, `Actor(id) (*Actor, bool)`
- `factory.go` — `Factory` struct (skeleton; future registry fields)
- `state_factory.go` — `Factory.NewState(StateConfig) (*State, error)`; `StateConfig` stub for save/load
- `actor.go` — `Actor` struct; exported read methods: `ID`, `HP`, `MaxHP`, `IsDead`, `HasFeature`, `HasEffect`, `Features() feature.Manager`, `Effects() effect.Manager`; **unexported** mutation methods: `applyDamage`, `addFeature`, `removeFeature`, `addEffect`, `removeEffect`, `tickEffects`
- `actor_factory.go` — `ActorConfig`, `Factory.NewActor(ActorConfig) (*Actor, error)`
- `class.go` — `ClassProgress { Class ClassKey; Level int }`
- `reduce.go` — `Reduce(s *State, e events.Event)` dispatch; `actorFor` nil-guard helper
- `reduce_combat.go` — `reduceDamageDealt` → `applyDamage`; `reduceHitPointsChanged` no-op
- `reduce_effect.go` — `reduceEffectApplied` → `addEffect`; `reduceEffectExpired` → `removeEffect`
- `reduce_feature.go` — `reduceFeatureRemoved` → `removeFeature`; `reduceFeatureGranted` TODO
- `reduce_turn.go` — all stubs (needs Actor action budget fields)

### `internal/domain/specs/class/`
- `spec.go` — `LevelGrant`, `ClassSpec`
- `barbarian.go` — Barbarian progression (levels 1–3 stubbed)

### `internal/domain/registry/`
- `registry.go` — `Registry` struct, `New()` initialises and registers builtins
- `class_registry.go` — `ClassRegistry`: `Register`, `Get`, `RegisterAll`

### `internal/domain/targeting/`
- `filter.go` — `Filter` bitmask, `Relation` enum, `Filter.Allows`
- `targeting.go` — `TargetMode`, `TargetSpec`

---

## Skeleton / Blocked

| Item | Blocked By |
|------|-----------|
| `resolve/attack.go` event emission | `ResolveAttackIntent` returns `nil` events — needs `Attack`/`DamageDealt` emitted |
| `state.reduceFeatureGranted` | Feature registry (construct feature from `FeatureKey`) |
| `state.reduceTurnStarted/Ended/BudgetSpent` | Actor action budget fields not yet on `Actor` |
| `resolve` BeforeRoll/ModifyRoll/AfterRoll dispatch | `feature.Manager` missing `BeforeRoll/ModifyRoll/AfterRoll` pre-indexed slices |
| `feature` builtins | `feature.Feature` interface exists; no concrete implementations yet |
| `effect` builtins | `effect.Manager` exists; no concrete effect implementations yet |
| `state.Factory` registry fields | Species + feature registries |

---

## Not Started

- `internal/domain/rules/` — derived queries (AC, attack bonus, advantage, etc.)
- `internal/domain/progression/` — chargen, level-up, grants
- `internal/controller/` — turn loop, event application, RNG injection
- `internal/adapters/` — UI, save/load, net

---

## Next Up

`ResolveAttackIntent` needs to emit events. Current gap: after the roll resolves, it returns `nil` instead of `[]events.Event{events.Attack{...}, events.DamageDealt{...}}`. That + wiring `resolve → state.Reduce` completes the first end-to-end path.
