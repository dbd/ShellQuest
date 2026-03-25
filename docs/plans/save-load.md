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
| Param type | `types.Param{Value, Default, Hint}` + `types.Saveable` interface — both defined in `types`; shared by Actor, features, and game |
| Actor serialization | `Actor.ToParams() map[string]types.Param` inside state package; `NewActor(id, params map[string]any, ctx)` replaces `ActorConfig` |
| Feature serialization | `types.Saveable` — only non-effect features (e.g. Rage) implement it; effect-spawned features reconstructed from effects on load |
| Effect serialization | `types.Effect` is all exported simple types — JSON directly, no special handling |
| Item serialization | `items.Item` implements `types.Saveable`; factory takes `map[string]any` params — same pattern as Actor and features |
| Game-level state | `game.Game.ToParams() map[string]Param` — mode, combat order/index/round, exploration order/index; `NewGame` takes `map[string]any` |
| ID counters | Scan all IDs in save, find max per type, `types.RestoreIDCounters(...)` before reconstruction |
| Save trigger | New `CommandSave` in server command channel; TODO: add auto-save at round start later |

---

## Save File Shape

```json
{
  "version": 1,
  "game": { "mode": 1, "combat_order": [1,2], "combat_index": 0, "combat_round": 2, "exploration_order": [1,2], "exploration_index": 0 },
  "id_counters": { "actor": 2, "feature_instance": 5, "item_instance": 3, "area": 1 },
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
        "features": [ { "type": "rage", "id": 5, "params": { "class": "barbarian", "used": 2, "uses": 3 } } ],
        "effects": [ { "Type": "raging", "FeatureSourceID": 5, "ActorSourceID": 1, "Concentration": false, "Duration": 3, "Ticks": 2 } ],
        "inventory": [ { "id": 10, "name": "Dagger", "spec": { "Key": "dagger", ... } } ],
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

### Step 1 — `internal/domain/types/`

**New file `types/param.go`**
```go
type ParamHint int

const (
    HintString ParamHint = iota
    HintInt
    HintBool
    HintStats           // types.Stats
    HintAllegiance      // types.Allegiance
    HintClassMap        // map[types.ClassKey]int
    HintSpellSlotState  // types.SpellSlotState
    HintTurnBudget      // types.TurnBudget
    HintFeatureSlice    // []map[string]any (serialized Saveable features)
    HintEffectSlice     // []*types.Effect
    HintInventory       // []map[string]any — each item serialized via Item.ToParams()
    HintEquipment       // types.ActorEquipment
    HintItemTemplate    // types.ItemTemplate — full spec stored inline on item params
)

type Param struct {
    Value   any
    Default any
    Hint    ParamHint
}

// Saveable is implemented by any object that can produce its own save params.
// Both feature.Feature implementations and state.Actor implement this.
type Saveable interface {
    ToParams() map[string]Param
}
```

`types` is stdlib-only — `Param` and `Saveable` use only `any` and `int`. Build passes.

**`types/id.go`**
Add `RestoreIDCounters(actor, featureInstance, itemInstance, area uint64)` that calls `Store()` on each atomic.

---

### Step 2 — `internal/domain/feature/`

`Feature` interface is unchanged. All changes are additive.

**`feature/feature.go`**
No changes — `Saveable` is not defined here. Features that have save state implement `types.Saveable` independently alongside `Feature`.

**`feature/class/rage.go`**
- Implement `Saveable.ToParams()` returning:
  ```go
  {"class": {Value: string(r.classKey), Default: "barbarian", Hint: HintString},
   "used":  {Value: r.used,             Default: 0,           Hint: HintInt},
   "uses":  {Value: r.uses,             Default: 2,           Hint: HintInt}}
  ```

**`feature/class/register.go`**
- Fix bug: line 28 sets `c.used = uses` — should be `c.uses = uses`.
- Factory keys match what `ToParams()` produces — factory is the inverse of `ToParams()`.

**`feature/effects/raging.go` / `register.go`**
- No changes — Raging is not `Saveable`.

Build passes — `Feature` interface unchanged.

---

### Step 3 — `internal/domain/items/item.go`

Apply the same pattern as Actor and features.

- `Item.ToParams() map[string]types.Param` — returns `id`, `name`, and the full `spec` (as `HintItemTemplate`) since items are variants that carry their own data.
- Refactor `NewItem` to accept `(params map[string]any)` — reads from params with defaults, same factory pattern. Bypasses `NewItemInstanceID()` when `id` is present in params.

`HintItemTemplate` added to `types/param.go` alongside the other hints.

Build passes.

---

### Step 4 — `internal/domain/state/`

**`state/actor.go`**
Add `ToParams() map[string]types.Param` using Option B (nested structs as Value):
```go
func (a *Actor) ToParams() map[string]types.Param {
    return map[string]types.Param{
        "name":            {Value: a.name,           Default: "",                        Hint: HintString},
        "hp":              {Value: a.hp,             Default: 0,                         Hint: HintInt},
        "max_hp":          {Value: a.maxHp,          Default: 0,                         Hint: HintInt},
        "base_move_speed": {Value: a.baseMoveSpeed,  Default: types.DistanceFeet(30),    Hint: HintInt},
        "stats":           {Value: a.baseStats,      Default: types.Stats{},             Hint: HintStats},
        "allegiance":      {Value: a.allegiance,     Default: types.Allegiance{},        Hint: HintAllegiance},
        "classes":         {Value: classMap(a),      Default: map[types.ClassKey]int{},  Hint: HintClassMap},
        "spell_slot_state":{Value: a.spellSlotState, Default: types.SpellSlotState{},   Hint: HintSpellSlotState},
        "action_economy":  {Value: a.actionEconomy,  Default: types.TurnBudget{},        Hint: HintTurnBudget},
        "features":        {Value: saveableParams(a.features), Default: nil,             Hint: HintFeatureSlice},
        "effects":         {Value: a.effects.All(),  Default: nil,                       Hint: HintEffectSlice},
        "inventory":       {Value: a.inventory,      Default: nil,                       Hint: HintInventory},
        "equipment":       {Value: a.equipment,      Default: types.ActorEquipment{},    Hint: HintEquipment},
    }
}
```
`saveableParams` is a package-private helper that iterates `a.features.All()`, type-asserts each to `feature.Saveable`, and collects `{type, id, params}` entries.
`classMap` is a helper that converts `a.classes` to `map[types.ClassKey]int`.

**`state/actor_factory.go`**
- Replace `ActorConfig` with `NewActor(id types.ActorID, params map[string]any, ctx ActorCtx)`.
- Factory creates a zero-value `Actor`, calls `a.ToParams()` to get the schema, then for each key reads from `params` using the hint (cast to correct type) with fallback to `param.Default`.
- Effect-spawned features are reconstructed after effects: for each loaded effect, call `effect.FeatureTypeKeyForEffect` — if a key is returned, call `featureReg.NewWithParams`; if not (e.g. Incapacitated), the effect is already restored and no feature needs spawning.
- Existing callers in `main.go` switch to passing `map[string]any{"name": "Bobert", "hp": 30, ...}`. Tests use `testutil` actor and are unaffected.

Build passes.

---

### Step 5 — `internal/game/`

Apply the same pattern at the game level.

**`game/game.go`**
- Add `ToParams() map[string]types.Param` returning mode, combat order/index/round, exploration order/index.
- Refactor `Config` / `NewGame` to accept `map[string]any` and use ToParams schema + defaults — same factory pattern.

**`game/command.go`**
- Add `CommandSave struct { Path string }` implementing `Command`.

**`game/server.go`**
- Handle `CommandSave`: collect `actor.ToParams()` for each actor, call `game.ToParams()`, assemble `SaveFile`, pass to `save.Adapter.Save(path, data)`.
- Add TODO: auto-save at top of each round.

Build passes.

---

### Step 6 — `internal/adapters/save/` (new package)

**`adapters/save/dto.go`**
`SaveFile` struct (top-level JSON shape): `Version`, `Game map[string]any`, `IDCounters`, `Actors []ActorEntry{ID, Params}`, `World`.
`World` serializes `world.World` directly (all exported fields).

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
//   1. types.RestoreIDCounters
//   2. Per actor: NewActor(id, params, ctx) — factory handles Saveable features,
//      effects, and effect-spawned feature reconstruction internally
//   3. Reconstruct world
//   4. state.Factory.NewState with actors + world
func (a *Adapter) Reconstruct(sf SaveFile, stateFac *state.Factory, sink trace.Sink) (*state.State, map[string]any, error)
```

No changes to `feature.Ctx`. Dependency: `adapters/save` → `game`, `domain/*`, `trace` only.

Build passes.

---

## Verification

1. `make build` passes after each step.
2. `make test` — all existing tests pass (testutil actors unaffected; no behavior changes until step 6).
3. Manual: start game, deal damage, send `CommandSave`, verify `saves/game.json` has correct HP and feature params.
4. Manual: `Adapter.Load` + `Reconstruct`, start game from loaded state — HP matches, Rage uses restored, Raging effect ticks correctly, hook caches rebuilt.
5. Manual: corrupt `version` in JSON, verify `Load` returns an error.
