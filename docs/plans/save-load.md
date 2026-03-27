# Save / Load

## Context

The game currently has no persistence. A player's full session is lost on exit.
The README lists "clean save/load" as a primary goal and documents the intended approach:
state is serialized as a snapshot of simple types; keys are stored, not specs;
caches are rebuilt on load via `Add()`. This plan implements that.

---

## Design Decisions

| Decision | Choice |
|---|---|
| Format | JSON (`encoding/json`) |
| Save location | `saves/` relative to binary |
| Versioning | `Version int` at top level; error on mismatch |
| Param type | `types.Param{Default, Hint, Get, Set}` + `types.Saveable` — defined in `types`; shared by Actor, features, items, and game |
| Actor serialization | `Actor.ToParams()` inside state package; `NewActor(id, params, ctx)` replaces `ActorConfig` |
| Feature serialization | All features implementing `types.Saveable` are saved — including effect-spawned features (e.g. Raging has `attacked`/`targeted` state that must persist; reconstructing from the effect would reset it, enabling save-scumming). Link to parent effect preserved via `FeatureSourceID`. |
| Effect serialization | All effects saved directly; some (e.g. Incapacitated) are not feature-spawned so must be saved regardless |
| Item serialization | `items.Item` implements `types.Saveable`; `items.Registry` mirrors `feature.Registry` — factory closures keyed by `ItemKey`; params carry base key + per-instance modifications (name, tags, etc.); no full template saved inline |
| Game-level state | `game.Game.ToParams()` — mode, combat order/index/round, exploration order/index; `NewGame` takes `map[string]any` |
| ID counters | `types.RestoreIDCounters(actor, featureInstance, classInstance, spell, itemInstance, area)` before reconstruction |
| Save trigger | New `CommandSave` in server command channel; TODO: add auto-save at round start later |

---

## Save File Shape

```json
{
  "version": 1,
  "game": { "mode": 1, "combat_order": [1,2], "combat_index": 0, "combat_round": 2, "exploration_order": [1,2], "exploration_index": 0 },
  "id_counters": { "actor": 2, "feature_instance": 5, "class_instance": 0, "spell": 0, "item_instance": 3, "area": 1 },
  "actors": [
    {
      "id": 1,
      "params": {
        "name": "Bobert", "hp": 20, "max_hp": 30, "base_move_speed": 30,
        "stats": { "Strength": 18, ... },
        "allegiance": { "Primary": "player", "Tags": {} },
        "classes": { "barbarian": 3 },
        "spell_slot_state": { "EffectiveCasterLevel": 0, "SlotsMax": [...], "SlotsCurrent": [...] },
        "action_economy": { "ActionsUsed": 0, "AttacksUsed": 0, "BonusActionUsed": false, "ReactionUsed": false, "MovementUsed": 0 },
        "features": [ { "type": "rage", "params": { "id": 5, "class": "barbarian", "used": 2, "uses": 3 } } ],
        "effects": [ { "Type": "raging", "FeatureSourceID": 5, "ActorSourceID": 1, "Concentration": false, "Duration": 3, "Ticks": 2 } ],
        "inventory": [ { "key": "item.weapon.dagger", "name": "Dagger of Fire", "tags": ["fire"] } ],
        "equipment": { "Weapon": 10, "Armor": null }
      }
    }
  ],
  "world": {
    "ID": 1, "Width": 20, "Height": 20,
    "ActorPos": { "1": { "X": 5, "Y": 3 } },
    "Occupant": { ... },
    "Opaque": [...], "Blocked": [...]
  }
}
```

---

## Implementation Steps

Each step leaves `make build` green.

---

### ~~Step 1~~ — `internal/domain/types/` ✓ DONE

`types/param.go` — `ParamHint` constants (`HintString`, `HintID`, `HintBool`, `HintInt`, `HintTags` + future hints), `Param{Default, Hint, Get, Set}`, `Params` alias, `Saveable` interface, `ApplyParams` — fully implemented. `HintTags` non-nil path has two remaining bugs (moved to Step 3): `param.Default.([]string)` panics (default is `Tags{}`), and `param.Set(v)` passes `[]string` instead of the built `Tags`.

`types/tags.go` — `TagFromString(s string) Tag` implemented (switch on scoped strings e.g. `"tag.damage.fire"`); serves the same purpose as the originally planned `TagLookup` map.

`types/id.go` — `RestoreIDCounters(actor, featureInstance, classInstance, spell, itemInstance, area uint64)` — fully implemented.

---

### ~~Step 2~~ — `internal/domain/feature/` ✓ DONE

`feature/registry.go` — `Factory` signature is `func(params map[string]any, ctx Ctx) (Feature, error)`; `id` removed — factories own ID generation via `ToParams`/`ApplyParams`. `NewWithParams` no longer takes `id`.

`feature/class/rage.go` — implements `types.Saveable.ToParams()` with `Get`/`Set` closures for `id`, `class`, `used`, `uses`. ID `Set` generates via `types.NewFeatureInstanceID()` when value is 0.

`feature/class/register.go` — factory calls `ApplyParams(c.ToParams(), params)`.

`feature/effects/raging.go` — implements `types.Saveable.ToParams()` with `Get`/`Set` closures for `id`, `class`, `attacked`, `targeted`; saved alongside all other features.

---

### Step 3 — `internal/domain/items/` (in progress)

**Done:**
- `items/registry.go` — mirrors `feature/registry.go`; `Factory func(id types.ItemInstanceID, params map[string]any, ctx Ctx) (types.Item, error)`; `RegisterFactory` / `NewWithParams`.
- `items/item.go` — `ToParams()` with pointer receiver; `"id"`, `"name"`, `"key"`, `"tags"` params; `setTags` merges into `spec.Weapon.Tags` / `spec.Armor.Tags` via pointer fields.
- `items/weapon/register.go` — `RegisterWeapons` factory for dagger exists.

**Remaining:**

`types/param.go` — fix `HintTags` non-nil path:
- Use `[]string{}` as the `utils.StringSlice` fallback (not `param.Default.([]string)` — default is `Tags{}`).
- Pass built `tags` (`Tags`) to `param.Set`, not `v` (`[]string`).

`items/item.go` — two remaining bugs:
--- `"id"` uses `HintInt` — must be `HintID` (default is `uint64(0)`, and the non-nil path calls `param.Default.(int)` which panics).
--- `"key"` `Set` does `v.(types.ItemKey)` — JSON delivers `string`; must be `types.ItemKey(v.(string))`.

--- `items/registry.go` — remove `id` from `Factory` and `NewWithParams` to match `feature/registry.go`; ID generation is handled in the `"id"` param `Set` closure (generate when 0, restore when non-zero).

--- `items/weapon/register.go` — replace inline param-apply loop with `types.ApplyParams(i.ToParams(), params)`; remove `id` parameter handling (factory no longer receives `id`).

Build passes.

---

### Step 4 — `internal/domain/state/`

**`state/actor.go`**

Add `ToParams() map[string]types.Param`:
```go
func (a *Actor) ToParams() map[string]types.Param {
    return map[string]types.Param{
        "name":            {Default: "",                        Hint: HintString,        Get: func() any { return a.name },            Set: func(v any) { a.name = v.(string) }},
        "hp":              {Default: 0,                         Hint: HintInt,           Get: func() any { return a.hp },              Set: func(v any) { a.hp = v.(int) }},
        "max_hp":          {Default: 0,                         Hint: HintInt,           Get: func() any { return a.maxHp },           Set: func(v any) { a.maxHp = v.(int) }},
        "base_move_speed": {Default: types.DistanceFeet(30),    Hint: HintInt,           Get: func() any { return a.baseMoveSpeed },   Set: func(v any) { a.baseMoveSpeed = v.(types.DistanceFeet) }},
        "stats":           {Default: types.Stats{},             Hint: HintStats,         Get: func() any { return a.baseStats },       Set: func(v any) { a.baseStats = v.(types.Stats) }},
        "allegiance":      {Default: types.Allegiance{},        Hint: HintAllegiance,    Get: func() any { return a.allegiance },      Set: func(v any) { a.allegiance = v.(types.Allegiance) }},
        "classes":         {Default: map[types.ClassKey]int{},  Hint: HintClassMap,      Get: func() any { return classMap(a) },       Set: func(v any) { applyClassMap(a, v) }},
        "spell_slot_state":{Default: types.SpellSlotState{},    Hint: HintSpellSlotState,Get: func() any { return a.spellSlotState },  Set: func(v any) { a.spellSlotState = v.(types.SpellSlotState) }},
        "action_economy":  {Default: types.TurnBudget{},        Hint: HintTurnBudget,    Get: func() any { return a.actionEconomy },   Set: func(v any) { a.actionEconomy = v.(types.TurnBudget) }},
        "features":        {Default: nil,                       Hint: HintFeatureSlice,  Get: func() any { return saveableParams(a.features) }, Set: func(v any) { /* handled by factory */ }},
        "effects":         {Default: nil,                       Hint: HintEffectSlice,   Get: func() any { return a.effects.All() },   Set: func(v any) { /* handled by factory */ }},
        "inventory":       {Default: nil,                       Hint: HintInventory,     Get: func() any { return a.inventory },       Set: func(v any) { /* handled by factory */ }},
        "equipment":       {Default: types.ActorEquipment{},    Hint: HintEquipment,     Get: func() any { return a.equipment },       Set: func(v any) { a.equipment = v.(types.ActorEquipment) }},
    }
}
```
- `features`, `effects`, `inventory` have no-op `Set` — the factory handles reconstruction since they require registry lookups.
- `saveableParams` — package-private helper: iterates `a.features.All()`, type-asserts each to `types.Saveable`, collects `{type, id, params}`.
- `classMap` / `applyClassMap` — package-private helpers converting between `map[ClassKey]ClassProgress` and `map[ClassKey]int`.

**`state/actor_factory.go`**

- Replace `ActorConfig` with `NewActor(id types.ActorID, params map[string]any, ctx ActorCtx)`.
- Creates a zero-value `Actor`, calls `a.ToParams()` for schema, applies each param via hint conversion + `p.Set(v)`, falling back to `p.Default`.
- After scalar params are applied, reconstructs in order:
  1. Effects — deserialize `[]*types.Effect` from `params["effects"]`
  2. Features — reconstruct all from `params["features"]` via `featureReg.NewWithParams(type, featureParams, ctx)`; includes effect-spawned features (e.g. Raging) with full saved state; `id` is inside `featureParams` and restored via the `Set` closure
  3. Inventory items — reconstruct from `params["inventory"]` via `itemReg.NewWithParams(key, itemParams, ctx)`
- Callers in `main.go` switch to `map[string]any{"name": "Bobert", "hp": 30, ...}`. Tests use `testutil` actor and are unaffected.

Build passes.

---

### Step 5 — `internal/game/`

**`game/game.go`**
- Add `ToParams() map[string]types.Param` — mode, combat order/index/round, exploration order/index, all with `Get`/`Set`.
- Refactor `Config` / `NewGame` to accept `map[string]any`, iterate `ToParams()` schema, apply with defaults.

**`game/command.go`**
- Add `CommandSave struct { Path string }` implementing `Command`.

**`game/server.go`**
- Handle `CommandSave`: for each actor call `actor.ToParams()` + `p.Get()`, call `game.ToParams()` + `p.Get()`, assemble `SaveFile`, call `save.Adapter.Save(path, sf)`.
- TODO: auto-save at top of each round.

Build passes.

---

### Step 6 — `internal/adapters/save/` (new package)

**`adapters/save/dto.go`**
`SaveFile`: `Version int`, `Game map[string]any`, `IDCounters`, `Actors []ActorEntry{ID uint64, Params map[string]any}`, `World` (serializes `world.World` directly — all exported fields).

**`adapters/save/save.go`**
```go
type Adapter struct{ featureReg *feature.Registry }

func NewAdapter(featureReg *feature.Registry) *Adapter

// Save marshals SaveFile to JSON, writes to path (creates saves/ dir if needed).
func (a *Adapter) Save(path string, sf SaveFile) error

// Load reads and unmarshals. Returns error if version mismatch.
func (a *Adapter) Load(path string) (SaveFile, error)

// Reconstruct builds *state.State + game params from a loaded SaveFile.
// Order:
//   1. types.RestoreIDCounters(sf.IDCounters...)
//   2. Per actor: state.NewActor(id, params, ctx) — factory handles all reconstruction
//   3. Reconstruct world from sf.World
//   4. state.Factory.NewState with actors + world
//   Returns state + raw game params map for caller to pass into game.NewGame.
func (a *Adapter) Reconstruct(sf SaveFile, stateFac *state.Factory, sink trace.Sink) (*state.State, map[string]any, error)
```

`applyParams(schema map[string]types.Param, loaded map[string]any)` — shared helper used by all factories; handles hint-based JSON type conversion (e.g. `float64` → `int`) before calling `p.Set`.

Dependency: `adapters/save` → `game`, `domain/*`, `trace` only. Domain never imports the adapter.

Build passes.

---

## Verification

1. `make build` passes after each step.
2. `make test` — all existing tests pass (testutil actors unaffected; no behavior changes until step 6).
3. Manual: start game, deal damage, send `CommandSave`, verify `saves/game.json` has correct HP and feature params.
4. Manual: `Adapter.Load` + `Reconstruct`, start game from loaded state — HP matches, Rage uses restored, Raging effect ticks correctly, hook caches rebuilt.
5. Manual: corrupt `version` in JSON, verify `Load` returns an error.
