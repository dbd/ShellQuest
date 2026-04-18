# Plan: WorldSnapshot → WorldGenerationSpec

## Context

The world is now procedurally generated via `WorldGenerationSpec` + an RNG seed. The
client can regenerate an identical world from those two inputs alone, so the snapshot
no longer needs to carry tile data (Opaque/Blocked maps). Shrinking the snapshot also
lets the client render real walls (box-drawing characters) by regenerating the
`*world.World` locally instead of treating every non-actor tile as `'·'`.

The same principle extends to save files: `WorldDTO` (raw Opaque/Blocked arrays) is
replaced by a spec + seed, and actor positions are preserved separately.

---

## Changes

### 1. Add `Seed uint64` to `WorldGenerationSpec`
**File:** `internal/domain/procedural/world/world.go`

```go
type WorldGenerationSpec struct {
    Width      int
    Height     int
    FillRatio  float64
    Iterations int
    Algo       WorldAlgorithm
    Seed       uint64   // NEW
}
```

The caller sets `Seed` before passing the spec to `WorldGenerator`. `WorldGenerator.Rng`
stays injected by the caller (using `rand.NewSeeded(spec.Seed)`).

---

### 2. `WorldSnapshot` — replace `Width`/`Height` with `Spec`
**File:** `internal/game/snapshot.go`

```go
type WorldSnapshot struct {
    Spec     pcg_world.WorldGenerationSpec
    ActorPos map[types.ActorID]types.Pos
}
```

Width and Height are now `Spec.Width` / `Spec.Height`. Update the `Snapshot()` method
to populate `Spec` from `g.worldSpec` (see step 3).

---

### 3. Store `worldSpec` on `Game`
**File:** `internal/game/game.go`

- Add `worldSpec pcg_world.WorldGenerationSpec` field to `Game`.
- Add `WorldSpec pcg_world.WorldGenerationSpec` to `Config`.
- In `NewGame`, set `g.worldSpec = cfg.WorldSpec`.
- Add accessor `func (g *Game) WorldSpec() pcg_world.WorldGenerationSpec`.

`Snapshot()` reads `g.worldSpec` when building `WorldSnapshot.Spec`.

---

### 4. `StateConfig` — accept pre-built `*world.World`
**File:** `internal/domain/state/state_factory.go`

```go
type StateConfig struct {
    Sink  trace.Sink
    World *world.World  // NEW: nil → fall back to NewSimpleWorld()
}
```

`NewState`: if `cfg.World != nil` use it; otherwise `world.NewSimpleWorld()`.

This keeps `state` free of any `procedural/world` or `rand` imports.

---

### 5. Wire world generation in `cmd/spsq/main.go`
**File:** `cmd/spsq/main.go`

**New game path:**
```go
seed := rand.NewUInt64()
spec := pcg_world.WorldGenerationSpec{
    Width: 60, Height: 60, FillRatio: 0.40,
    Iterations: 6, Algo: pcg_world.WorldCellularAutomata,
    Seed: seed,
}
worldRng := rand.NewSeeded(seed)
gen := pcg_world.WorldGenerator{Spec: spec, Rng: worldRng}
gw, err := gen.Generate()
// ...
s, err := fac.NewState(state.StateConfig{Sink: ssink, World: gw.World})
gameRng := rand.NewSeeded(seed)  // fresh RNG for game events
g = game.NewGame(game.Config{RNG: gameRng, Seed: seed, WorldSpec: spec, ...}, s)
```

Defaults mirror `cmd/printworld/main.go`: 60×60, FillRatio 0.40, 6 iterations.

**Load path:**
`save.Reconstruct` now returns the `WorldGenerationSpec` (see step 7). Pass it to
`game.Config.WorldSpec`.

---

### 6. `savedata.go` — replace `WorldDTO` with `WorldSpecDTO`
**File:** `internal/savedata/savedata.go`

- Remove `WorldDTO` (Opaque/Blocked arrays).
- Add `WorldSpecDTO` with spec fields + actor positions:

```go
type WorldSpecDTO struct {
    Width      int             `json:"width"`
    Height     int             `json:"height"`
    FillRatio  float64         `json:"fill_ratio"`
    Iterations int             `json:"iterations"`
    Algo       string          `json:"algo"`
    Seed       uint64          `json:"seed"`
    ActorPos   []ActorPosEntry `json:"actor_pos"`
    Occupant   []OccupantEntry `json:"occupant"`
}
```

- Change `SaveFile.World` to `WorldSpecDTO`.
- Bump `CurrentVersion` to `2`.

---

### 7. `internal/adapters/save/save.go` — SaveState and Reconstruct
**File:** `internal/adapters/save/save.go`

**`SaveState`** — add `worldSpec pcg_world.WorldGenerationSpec` parameter (after `w`).
Replace `WorldToDTO(w)` with a new `worldToSpecDTO(w, worldSpec)` that writes spec fields
plus `w.ActorPos` and `w.Occupant` (tile data is discarded).

```go
func worldToSpecDTO(w *world.World, spec pcg_world.WorldGenerationSpec) savedata.WorldSpecDTO {
    dto := savedata.WorldSpecDTO{
        Width: spec.Width, Height: spec.Height,
        FillRatio: spec.FillRatio, Iterations: spec.Iterations,
        Algo: string(spec.Algo), Seed: spec.Seed,
    }
    // copy ActorPos and Occupant from w
    ...
    return dto
}
```

**`Reconstruct`** — return `pcg_world.WorldGenerationSpec` as second return value.
Regenerate the world from the spec rather than restoring from tile data:

```go
spec := pcg_world.WorldGenerationSpec{
    Width: sf.World.Width, ..., Seed: sf.World.Seed,
}
gen := pcg_world.WorldGenerator{Spec: spec, Rng: rand.NewSeeded(spec.Seed)}
gw, _ := gen.Generate()
// apply saved ActorPos / Occupant onto gw.World
s, err := fac.NewState(state.StateConfig{World: gw.World})
...
return s, spec, sf.Game, nil
```

Also update the `server.go` call site: add `s.game.WorldSpec()` argument to `save.SaveState`.

---

### 8. Client — cache generated world, add `World` to `MapFrame`
**File:** `internal/client/client.go`

- Add to `Client` struct:
  ```go
  cachedWorldSpec *pcg_world.WorldGenerationSpec
  cachedWorld     *domain_world.World
  ```
- In `applySnapshot`, compare incoming spec to cached. If different, run:
  ```go
  gen := pcg_world.WorldGenerator{Spec: spec, Rng: rand.NewSeeded(spec.Seed)}
  gw, _ := gen.Generate()
  c.cachedWorld = gw.World
  c.cachedWorldSpec = &spec
  ```
- Add `World *domain_world.World` to `MapFrame`.
- Pass `c.cachedWorld` when building `MapFrame`.
- Keep building the `Glyphs` grid for actor positions (unchanged logic).

---

### 9. TUI map rendering — render walls from `MapFrame.World`
**File:** `internal/ui/tui/mapview.go`

Update `renderMap` to check `MapFrame.World` when non-nil. For each tile position:
- `World.IsOpaque(pos)` → `GetWallBorderCharacter(World, x, y)` (already exists in this file)
- Otherwise → `Glyphs[y][x]` (actor glyph or `'·'`)

Iterate using `MapFrame.Width` / `MapFrame.Height` rather than `len(rows)`.

---

## Key files

| File | Change |
|---|---|
| `internal/domain/procedural/world/world.go` | Add `Seed` to spec |
| `internal/game/game.go` | Add `worldSpec` field + Config entry + accessor |
| `internal/game/snapshot.go` | `WorldSnapshot` uses `Spec`; update `Snapshot()` |
| `internal/domain/state/state_factory.go` | `StateConfig.World` optional field |
| `internal/savedata/savedata.go` | `WorldSpecDTO`, bump version |
| `internal/adapters/save/save.go` | `SaveState` + `Reconstruct` |
| `internal/game/server.go` | Pass `WorldSpec()` to `SaveState` |
| `internal/client/client.go` | Cache world, add `World` to `MapFrame` |
| `internal/ui/tui/mapview.go` | Render walls via `World.IsOpaque` |
| `cmd/spsq/main.go` | Generate world at startup, pass spec to game |

---

## Verification

1. `make build` — confirms no import cycles or type errors.
2. Run `cmd/spsq` — world should be 60×60 procedural cave, walls rendered as box-drawing
   characters, actors movable to any floor tile.
3. Save with `S`, restart with `-load saves/save.json` — world regenerates identically
   (same seed), actor positions restore correctly.
4. Run `cmd/printworld` — unchanged; still uses its own spec/rng directly.
5. `make test` — existing tests pass; any snapshot tests may need `WorldSnapshot.Spec`
   populated.
