# World

Package: `internal/domain/world`

## Purpose

The world package holds the overworld: a tile map with the terrain of each tile. It is the counterpart of [Area](pkg-area) at a larger scale. `procedural/world` generates it (see [Procedural Generation](pkg-procedural)).

The package holds integers only, checked by `make boundaries`, so the same seed gives the same world on every platform.

---

## World Struct (`world.go`)

`World` holds `Width`, `Height`, `Tiles` (position → `world.Tile`) and `Spaces`.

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
| `Biome` | A `types.BiomeKind` |

Generation sets elevation, moisture and temperature between 0 and `2^63`, and gives every tile a biome. The biomes are listed in `types/biomes.go`, and `BiomesWater` and `BiomesLand` split them into water and land. `BiomeOcean` is salt water and `BiomeLake` is fresh.

`TileBiome(p)` returns the biome of the tile at `p`.

`Neighbors(p)` returns the 8 tiles around `p`, in the order of `types.Pos.Adjacent8`. Each has its `Pos`, which gives its direction. A neighbor off the map is `BiomeUnknown` with zero values, so check the biome before comparing its elevation.

---

## Tile Modification

`SetTileElevation(p, v)`, `SetTileMoisture(p, v)`, `SetTileTemperature(p, v)` and `SetTileBiome(p, b)` each change one field of the tile at `p` and keep the rest. They don't check bounds, so setting a position off the map adds a tile there.

`SetTileOcean(p)` makes the tile ocean at elevation 0. Moisture and temperature are kept. Forced ocean edges use it. Tiles below sea level only get their biome set, so the sea floor keeps its elevation.

---

## Space (`space.go`)

A `Space` is a connected region of one biome, counting diagonals. Every tile is in exactly one.

| Field | Meaning |
|---|---|
| `ID` | The space's index in `World.Spaces` |
| `Biome` | The biome of all its tiles |
| `Tiles` | Its positions |
| `WallDistances` | Each tile's distance from the space's edge. Tiles next to another biome or the map edge are 1 |
| `Centers` | The tiles furthest from the edge |

`WaterBodies()` returns the ocean and lake spaces. `SetSpaceBiome(id, b)` changes the biome of a space and all its tiles.

---

## What Is Missing

- **Rivers** — and the lakes they end in ([#116](https://github.com/dbd/ShellQuest/issues/116)).
- **Use in the game** — only `cmd/viewworld` creates a world. It isn't part of `State` or the save.
