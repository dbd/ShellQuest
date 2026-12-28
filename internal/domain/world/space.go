package world

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Space struct {
	ID            int
	Biome         types.BiomeKind
	Centers       []types.Pos
	WallDistances map[types.Pos]int
	Tiles         []types.Pos
}

func (w *World) WaterBodies() []Space {
	ss := []Space{}
	for _, s := range w.Spaces {
		if slices.Contains(types.BiomesWater, s.Biome) {
			ss = append(ss, s)
		}
	}
	return ss
}

func (w *World) SetSpaceBiome(id int, biome types.BiomeKind) {
	w.Spaces[id].Biome = biome
	for _, p := range w.Spaces[id].Tiles {
		w.SetTileBiome(p, biome)
	}
}
