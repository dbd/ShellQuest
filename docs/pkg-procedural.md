# Procedural Generation

Packages, all under `internal/domain/procedural`:

- `area` — generates areas
- `world` — generates the overworld
- `world/terrain` — the world's terrain steps
- `gridgen` — fills a `types.Grid` from a `types.GridLayer`
- `grid` — works on filled grids

## Purpose

Generates playable dungeon maps and the overworld at runtime. `procedural/area` and `procedural/world` are the orchestrators: each has a `Generator` with a spec and an RNG, and its `Generate` creates the runtime object and calls the steps that fill it in.

`procedural/area` turns a grid into a `*area.Area` (the same authoritative area type used at runtime) plus spatial metadata: detected open spaces, wall-distance maps, and center points. `GeneratedArea` wraps those results and carries the corridor-carving logic that connects isolated spaces. `procedural/world` fills in a `*world.World` (see [World](pkg-world)).

World generation, `gridgen` and `grid` use integer math only, checked by `make boundaries`, so the same seed gives the same map on every platform.

---

## Grid Layers (`types/pcg.go`)

`types.GridLayer` holds one grid generator's settings. `Kind` names the generator, and each generator reads only its own fields:

| Field | Used by | Meaning |
|---|---|---|
| `FillRatio` | Cellular automata | Per mille of tiles seeded as walls before smoothing; `400` is 40% |
| `Iterations` | Cellular automata | Smoothing passes |
| `Scale` | Perlin, jittered points | Perlin's lattice spacing, or the size of a jittered points cell, in tiles |
| `Octaves` | Perlin | Number of noise passes, each at half the spacing of the one before |
| `Persistence` | Perlin | Per mille of its weight each octave passes to the next |
| `ID` | Perlin | Hashed with the RNG's seed so layers differ. Set during generation, not in the spec |
| `Weight` | World terrain | The layer's share when layers are averaged |

---

## Area Generation (`procedural/area/area.go`)

`types.AreaGenerationSpec` (in `types/pcg.go`) holds the parameters: `Width`, `Height`, `Seed`, `Algo` (a `GridLayer`, currently always `GeneratorCellularAutomata`), and `PostProcessors`.

`Generator.Generate()` creates the `Area`, then `generateWalls` builds a `Grid[bool]` with the selected algorithm, copies it onto the area (solid cells become walls, the rest floor) and identifies the disconnected floor spaces. `Generate` then merges their wall-distance maps, calls `ConnectSpaces` to ensure all spaces are reachable and runs the spec's post processors. It returns a `GeneratedArea`.

`GeneratedArea` carries:
- `Area` — the fully constructed `*area.Area`
- `Spaces` — slice of identified `Space` values
- `WallDistance` — merged `map[types.Pos]int` across all spaces (used by `viewworld` to show depth)
- `Rng` — the RNG instance used, so the caller can re-seed or inspect the seed
- `PostProcessors` — the spec's post processors

---

## Cellular Automata (`procedural/gridgen/cellularAutomata.go`)

`CellularAutomata(g, layer, rng)` fills the grid in place and returns it, so grid steps can be chained. `true` is solid. It runs in three phases:

1. **Border** — solid cells are stamped on all four edges.
2. **Random fill** — `Width × Height × FillRatio / 1000` cells that are not already solid are set solid.
3. **Smoothing** — for each of the layer's `Iterations`, every cell is re-evaluated against its 8 neighbors; a neighbor off the grid counts as solid:
   - 5 or more solid neighbors → becomes (or stays) solid
   - 6 or more open neighbors → becomes open
   - The border is re-stamped after each pass to prevent edge erosion.

The result is cave-like organic rooms with occasional isolated pockets.

---

## Space Detection and Wall Distances (`procedural/area/spaces.go`)

### `identifySpaces`

Scans the wall grid row by row and calls `grid.FloodFill` on each open cell not yet in a space, so every contiguous open region becomes a distinct `Space`. Each space gets an integer ID assigned in scan order.

### Wall distances

`grid.EdgeDistances` fills in each space's `WallDistances` and `Centers`. `Centers` are the deepest points of the space, used as corridor endpoints.

### `Neighbor` and `ConnectSpaces`

`ConnectSpaces` runs a two-pass connectivity algorithm:

**First pass** — for every space, find the nearest other space (by center-to-center Chebyshev distance) and carve a corridor. `Neighbor.connect` walks from `StartPos` toward `EndPos` with an 81% probability of taking the next step along the Bresenham line (`types.Pos.Path`) and 19% of wandering to a random adjacent tile. This produces slightly organic corridors rather than straight lines.

**Second pass** — a reachability check walks the connection graph (treating each space's nearest connection as a directed edge) to find spaces that do not have a path back to space 0. Disconnected clusters are bridged by finding the nearest already-connected space among all neighbors and carving an additional corridor.

---

## Post Processors (`procedural/area/postProcessors.go`)

Run after `ConnectSpaces`, in the order the spec lists them. `ThreeSideDelete` turns a wall into floor when it is open on three cardinal sides.

---

## World Generation (`procedural/world/world.go`)

`types.WorldGenerationSpec` (in `types/pcg.go`) holds the parameters: `Width`, `Height`, `Elevation` and `Moisture` (lists of `GridLayer`), `Temperature` (its own layers plus two weights), `SeaLevel` (per mille of the map below the sea; `500` is half), and `PreProcessors`. It has no seed; the seed comes from the caller's `Rng`.

`Generator.Generate()` creates the `World`, runs the terrain steps in order, then runs the spec's pre-processors. It returns a `GeneratedWorld` with the `World`, the `Rng` and the `PreProcessors`.

### Terrain (`procedural/world/terrain`)

Each step takes the world and the spec, and writes its result onto the tiles.

| Step | Sets |
|---|---|
| `Elevation` | Elevation, from its noise layers |
| `Moisture` | Moisture, from its noise layers |
| `Temperature` | Temperature: the average of inverted elevation and its own noise, weighted by `ElevationWeight` and `TemperatureWeight`. High ground is colder |
| `SeaLevel` | `BiomeOcean` on every tile below the elevation that `SeaLevel` per mille of the map is under. The tiles keep their elevation |

`combineLayers` builds one component's noise. It gives each layer an ID hashed from the seed, the `TerrainComponent` and the layer's index, so no two layers come out the same. Then it averages the layers by `Weight`. The `TerrainComponent` values are part of the hash, so changing one changes every world.

### Pre-processors (`procedural/world/preProcessors.go`)

Run after the terrain steps, in the order the spec lists them. `OceanNorth`, `OceanEast`, `OceanSouth` and `OceanWest` each force ocean along one edge of the map, up to a tenth of the map deep. The coast is a straight line that varies by one tile either way. On maps under 30 tiles across it can go deeper than a tenth, up to 3 tiles.

They run after `SeaLevel`, so forced ocean is added to the sea level's share.

---

## Perlin Noise (`procedural/gridgen/perlin.go`)

`Perlin(g, layer, rng)` fills a `Grid[uint64]` with smooth noise between 0 and `2^63` and returns it. It only reads the RNG's seed and never draws from it, so the order layers run in doesn't matter. It averages `Octaves` passes, stopping early once the spacing drops below 2 tiles.

---

## Grid Operations (`procedural/grid`)

- `CombineUint64(grids, weights)` returns the weighted average of several grids. Weights below 1 are ignored. It panics on mismatched sizes, or when there are no grids or no positive weights.
- `Percentile(g, p)` returns the value that `p` per mille of the grid's cells are below. At 1000 it returns the highest value.
- `FloodFill(g, start, visited)` returns the cells connected to `start`, in 8 directions, that hold the same value. It marks them in `visited`.
- `EdgeDistances(g, tiles)` takes the cells of one space and returns each one's distance from the space's edge, and the cells furthest from it. Cells next to a different value or the edge of the grid are 1.

---

## Debug Tools

### `cmd/viewworld`

`go run ./cmd/viewworld` serves a local page (`localhost:8085`, or `-addr`) with a World tab and an Area tab. Both use the same seed. "Copy spec as Go" copies the open tab's spec as a Go literal, and "Reset spec" resets only that tab.

**World** tunes a `WorldGenerationSpec`. Every change to the seed, size, sea level, ocean edges or noise layers regenerates the world and redraws the elevation, moisture and temperature maps, one pixel per tile. Each map's colors run from its own lowest value to its highest; with ocean shown, from its lowest land value.

Layers are seeded by their index, so removing one changes the noise of the layers after it. Set a layer's weight to 0 to turn it off without that.

**Area** (`localhost:8085/#area`) tunes an `AreaGenerationSpec`: size, fill ratio, iterations and the `ThreeSideDelete` post processor. It starts at 60×60, fill ratio 400 per mille and 6 iterations.

- Walls are solid blocks, not the box-drawing characters the game uses.
- Floor shows its `WallDistance`, colored by the space it was in before `ConnectSpaces` ran.
- Floor carved by `ConnectSpaces` has no distance or space, and shows as a gray dot.

---

## What Is Missing

- **Algorithm variety** — only cellular automata is implemented; BSP rooms, drunkard's walk, and prefab-splice algorithms are planned.
- **Seeding from spec** — `AreaGenerationSpec` carries `Seed`, but `Generate` draws from the caller's `Rng`; callers (save, client, cmds) seed it with `rand.NewSeeded(spec.Seed)` themselves.
- **Actor placement** — `GeneratedArea` does not yet place actors or items; that is left to the caller.
- **Area metadata** — spaces are detected but not annotated (room type, biome, threat level).

---

## Next Steps

- Seed the generator from `Spec.Seed` itself rather than relying on each caller to pass a matching `Rng`.
- Add actor and item placement driven by space centers and `WallDistance` values (place enemies near centers, loot near walls).
