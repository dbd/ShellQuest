package terrain

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func Moisture(w *world.World, spec types.WorldGenerationSpec, rng rand.RNG) {
	g := combineLayers(spec.Moisture, w.Width, w.Height, types.TerrainMoisture, rng)
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			w.SetTileMoisture(p, g.Cell(p))
		}
	}
}
