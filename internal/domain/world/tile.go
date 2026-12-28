package world

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Tile struct {
	Pos         types.Pos
	Elevation   uint64
	Moisture    uint64
	Temperature uint64
	Biome       types.BiomeKind
}

func (w *World) SetTileOcean(p types.Pos) {
	w.SetTileBiome(p, types.BiomeOcean)
	w.SetTileElevation(p, 0)
}

func (w *World) TileBiome(p types.Pos) types.BiomeKind {
	return w.Tiles[p].Biome
}

func (w *World) SetTileElevation(p types.Pos, i uint64) {
	t := w.Tiles[p]
	t.Elevation = i
	w.Tiles[p] = t
}

func (w *World) SetTileMoisture(p types.Pos, i uint64) {
	t := w.Tiles[p]
	t.Moisture = i
	w.Tiles[p] = t
}

func (w *World) SetTileTemperature(p types.Pos, i uint64) {
	t := w.Tiles[p]
	t.Temperature = i
	w.Tiles[p] = t
}

func (w *World) SetTileBiome(p types.Pos, i types.BiomeKind) {
	t := w.Tiles[p]
	t.Biome = i
	w.Tiles[p] = t
}

func (w *World) Neighbors(p types.Pos) []Tile {
	// TODO: when areas are generated from the world, include the wall distance
	// on the tile to determine density of the biome, Distance 1 is a light
	// forest, as you move deeper in it becomes more dense
	ns := []Tile{}
	for _, n := range p.Adjacent8() {
		t, ok := w.Tiles[n]
		if !ok {
			t = Tile{Pos: n, Biome: types.BiomeUnknown}
		}
		ns = append(ns, t)
	}
	return ns
}
