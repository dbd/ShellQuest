package terrain

import (
	"cmp"
	"maps"
	"slices"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func temperatureSpec(elevationWeight, temperatureWeight int) types.WorldGenerationSpec {
	return types.WorldGenerationSpec{
		Elevation: []types.GridLayer{perlinLayer(16)},
		Temperature: types.TemperatureSpec{
			Layers:            []types.GridLayer{perlinLayer(8)},
			ElevationWeight:   elevationWeight,
			TemperatureWeight: temperatureWeight,
		},
	}
}

func TestTemperature_HigherIsNeverWarmer(t *testing.T) {
	rng := rand.NewSeeded(42)
	spec := temperatureSpec(1, 0)
	w := world.New(40, 25)
	Elevation(w, spec, rng)

	Temperature(w, spec, rng)

	tiles := slices.SortedFunc(maps.Values(w.Tiles), func(a, b world.Tile) int {
		return cmp.Compare(a.Elevation, b.Elevation)
	})
	if tiles[0].Temperature <= tiles[len(tiles)-1].Temperature {
		t.Errorf("lowest tile %+v isn't warmer than highest %+v", tiles[0], tiles[len(tiles)-1])
	}
	for i := 1; i < len(tiles); i++ {
		if tiles[i].Temperature > tiles[i-1].Temperature {
			t.Fatalf("higher tile %+v is warmer than %+v", tiles[i], tiles[i-1])
		}
	}
}

func TestTemperature_UsesTemperatureLayers(t *testing.T) {
	rng := rand.NewSeeded(42)
	spec := temperatureSpec(0, 1)
	w := world.New(40, 25)
	Elevation(w, spec, rng)

	Temperature(w, spec, rng)

	want := combineLayers(spec.Temperature.Layers, w.Width, w.Height, types.TerrainTemperature, rng)
	for p, tile := range w.Tiles {
		if tile.Temperature != want.Cell(p) {
			t.Fatalf("temperature at %v = %d, want %d", p, tile.Temperature, want.Cell(p))
		}
	}
}
