package terrain

import (
	"github.com/dbd/ShellQuest/internal/domain/procedural/grid"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func Temperature(w *world.World, spec types.WorldGenerationSpec, rng rand.RNG) {
	tg := combineLayers(spec.Temperature.Layers, w.Width, w.Height, types.TerrainTemperature, rng)
	eg := gridFromWorld(w, types.TerrainElevation)
	ieg := types.NewGrid[uint64](w.Width, w.Height)
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			ieg.Set(p, 1<<63-eg.Cell(p))
		}
	}
	g := grid.CombineUint64([]*types.Grid[uint64]{tg, ieg}, []int{spec.Temperature.TemperatureWeight, spec.Temperature.ElevationWeight})
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			w.SetTileTemperature(p, g.Cell(p))
		}
	}
}
