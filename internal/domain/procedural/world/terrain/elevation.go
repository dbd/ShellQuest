package terrain

import (
	"github.com/dbd/ShellQuest/internal/domain/procedural/grid"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func Elevation(w *world.World, spec types.WorldGenerationSpec, rng rand.RNG) {
	g := combineLayers(spec.Elevation, w.Width, w.Height, types.TerrainElevation, rng)
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			w.SetTileElevation(p, g.Cell(p))
		}
	}
}

func SeaLevel(w *world.World, spec types.WorldGenerationSpec) {
	eg := gridFromWorld(w, types.TerrainElevation)
	sl := grid.Percentile(eg, spec.SeaLevel)
	for p, e := range eg.Cells {
		if e < sl {
			w.SetTileBiome(p, types.BiomeOcean)
		}
	}
}
