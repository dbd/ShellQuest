package terrain

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func TestMoisture_KeepsElevation(t *testing.T) {
	rng := rand.NewSeeded(42)
	spec := types.WorldGenerationSpec{
		Elevation: []types.GridLayer{perlinLayer(16)},
		Moisture:  []types.GridLayer{perlinLayer(8)},
	}
	w := world.New(40, 25)
	Elevation(w, spec, rng)
	before := make(map[types.Pos]uint64)
	for p, tile := range w.Tiles {
		before[p] = tile.Elevation
	}

	Moisture(w, spec, rng)

	for p, tile := range w.Tiles {
		if tile.Elevation != before[p] {
			t.Fatalf("elevation at %v = %d, want %d", p, tile.Elevation, before[p])
		}
	}
}

func TestMoisture_UsesMoistureLayers(t *testing.T) {
	rng := rand.NewSeeded(42)
	spec := types.WorldGenerationSpec{
		Elevation: []types.GridLayer{perlinLayer(16)},
		Moisture:  []types.GridLayer{perlinLayer(8)},
	}
	w := world.New(40, 25)

	Moisture(w, spec, rng)

	want := combineLayers(spec.Moisture, w.Width, w.Height, types.TerrainMoisture, rng)
	for p, tile := range w.Tiles {
		if tile.Moisture != want.Cell(p) {
			t.Fatalf("moisture at %v = %d, want %d", p, tile.Moisture, want.Cell(p))
		}
	}
}
