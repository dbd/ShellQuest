package terrain

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func Elevation(w *world.World, spec types.WorldGenerationSpec, rng rand.RNG) {
	g := combineLayers(spec.Elevation, w.Width, w.Height, types.TerrainElevation, rng)
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			w.SetElevation(p, g.Cell(p))
		}
	}
}
