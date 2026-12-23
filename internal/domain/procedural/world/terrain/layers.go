package terrain

import (
	"github.com/dbd/ShellQuest/internal/domain/procedural/grid"
	"github.com/dbd/ShellQuest/internal/domain/procedural/gridgen"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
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

func gridFromWorld(w *world.World, component types.TerrainComponent) *types.Grid[uint64] {
	g := types.NewGrid[uint64](w.Width, w.Height)
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			switch component {
			case types.TerrainMoisture:
				g.Set(p, w.Tiles[p].Moisture)
			case types.TerrainTemperature:
				g.Set(p, w.Tiles[p].Temperature)
			case types.TerrainElevation:
				g.Set(p, w.Tiles[p].Elevation)
			}
		}
	}
	return g
}
