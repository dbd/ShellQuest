package terrain

import (
	"github.com/dbd/ShellQuest/internal/domain/procedural/grid"
	"github.com/dbd/ShellQuest/internal/domain/procedural/gridgen"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func combineLayers(layers []types.GridLayer, width, height int, component types.TerrainComponent, rng rand.RNG) *types.Grid[uint64] {
	grids := []*types.Grid[uint64]{}
	weights := []int{}
	for i, l := range layers {
		g := types.NewGrid[uint64](width, height)
		l.ID = rand.Hash(rng.Seed(), uint64(component), uint64(i))
		switch l.Kind {
		case types.GeneratorPerlin:
			g = gridgen.Perlin(g, l, rng)
		default:
			g = gridgen.Perlin(g, l, rng)
		}
		grids = append(grids, g)
		weights = append(weights, l.Weight)
	}
	return grid.CombineUint64(grids, weights)

}
