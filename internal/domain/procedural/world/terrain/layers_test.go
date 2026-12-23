package terrain

import (
	"maps"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func perlinLayer(scale int) types.GridLayer {
	return types.GridLayer{Kind: types.GeneratorPerlin, Scale: scale, Weight: 1, Octaves: 1, Persistence: 500}
}

func TestCombineLayers_ComponentsDiffer(t *testing.T) {
	rng := rand.NewSeeded(42)
	layers := []types.GridLayer{perlinLayer(16)}

	elevation := combineLayers(layers, 40, 25, types.TerrainElevation, rng)
	moisture := combineLayers(layers, 40, 25, types.TerrainMoisture, rng)

	if maps.Equal(elevation.Cells, moisture.Cells) {
		t.Error("elevation and moisture with the same layers gave the same grid")
	}
}

func TestCombineLayers_UsesEveryLayer(t *testing.T) {
	rng := rand.NewSeeded(42)

	a := combineLayers([]types.GridLayer{perlinLayer(16), perlinLayer(8)}, 40, 25, types.TerrainElevation, rng)
	b := combineLayers([]types.GridLayer{perlinLayer(32), perlinLayer(8)}, 40, 25, types.TerrainElevation, rng)

	if maps.Equal(a.Cells, b.Cells) {
		t.Error("changing the first layer didn't change the combined grid")
	}
}
