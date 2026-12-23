package world

import "github.com/dbd/ShellQuest/internal/domain/types"

type Tile struct {
	Pos         types.Pos
	Elevation   uint64
	Moisture    uint64
	Temperature uint64
	Biome       types.Biome
}

func (w *World) SetOcean(p types.Pos) {
	w.Tiles[p] = Tile{
		Pos:   p,
		Biome: types.BiomeOcean,
	}
}
