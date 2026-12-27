# World

Package: `internal/domain/world`

## Purpose

The world package holds the overworld: a tile map with the terrain of each tile. It is the counterpart of [Area](pkg-area) at a larger scale. `procedural/world` generates it (see [Procedural Generation](pkg-procedural)).

The package holds integers only, checked by `make boundaries`, so the same seed gives the same world on every platform.

---

## World Struct (`world.go`)

`World` holds `Width`, `Height` and `Tiles` (position → `world.Tile`).

`New(width, height)` creates every tile with its position, `BiomeUnknown` and zero values.

A world tile is meant to cover 3x3 areas of 100x100 tiles, 1,500 ft a side. Nothing in the code uses this yet. See Scale in `docs/plans/universe-milestone.md`.

---

## Tile (`tile.go`)

| Field | Meaning |
|---|---|
| `Pos` | The tile's position |
| `Elevation` | 0 is lowest |
| `Moisture` | 0 is driest |
| `Temperature` | 0 is coldest |
| `Biome` | A `types.Biome` |

Generation sets elevation, moisture and temperature between 0 and `2^63`.

`types.Biome` (in `types/biomes.go`) is `BiomeOcean` for water and `BiomeUnknown` for all land, until the other biomes exist.

---

## Tile Modification

`SetElevation(p, v)`, `SetMoisture(p, v)`, `SetTemperature(p, v)` and `SetBiome(p, b)` each change one field of the tile at `p` and keep the rest. They don't check bounds, so setting a position off the map adds a tile there.

`SetOcean(p)` makes the tile ocean at elevation 0. Moisture and temperature are kept. Forced ocean edges use it. Tiles below sea level only get their biome set, so the sea floor keeps its elevation.

---

## What Is Missing

- **Biomes** — land has no biome yet ([#84](https://github.com/dbd/ShellQuest/issues/84)).
- **Use in the game** — only `cmd/printworld` and `cmd/viewworld` create a world. It isn't part of `State` or the save.
