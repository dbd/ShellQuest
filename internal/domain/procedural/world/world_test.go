package world

import (
	"maps"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func testSpec(seed uint64) types.WorldGenerationSpec {
	return types.WorldGenerationSpec{
		Width:  40,
		Height: 25,
		Seed:   seed,
		Elevation: []types.GridLayer{
			{Kind: types.GeneratorPerlin, Scale: 16, Weight: 1, Octaves: 3, Persistence: 500},
		},
		Moisture: []types.GridLayer{
			{Kind: types.GeneratorPerlin, Scale: 16, Weight: 1, Octaves: 3, Persistence: 500},
		},
		Temperature: types.TemperatureSpec{
			Layers: []types.GridLayer{
				{Kind: types.GeneratorPerlin, Scale: 16, Weight: 1, Octaves: 3, Persistence: 500},
			},
			ElevationWeight:   1,
			TemperatureWeight: 1,
		},
	}
}

func generate(t *testing.T, spec types.WorldGenerationSpec) GeneratedWorld {
	t.Helper()
	g := Generator{Spec: spec, Rng: rand.NewSeeded(spec.Seed)}
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return gw
}

func TestGenerate_WorldIsSpecSize(t *testing.T) {
	spec := testSpec(42)
	gw := generate(t, spec)

	if gw.World.Width != spec.Width || gw.World.Height != spec.Height {
		t.Errorf("size = %dx%d, want %dx%d", gw.World.Width, gw.World.Height, spec.Width, spec.Height)
	}
}

func TestGenerate_SeedDecidesTiles(t *testing.T) {
	first := generate(t, testSpec(42))
	again := generate(t, testSpec(42))
	other := generate(t, testSpec(43))

	if !maps.Equal(first.World.Tiles, again.World.Tiles) {
		t.Error("the same seed gave different tiles")
	}
	if maps.Equal(first.World.Tiles, other.World.Tiles) {
		t.Error("different seeds gave the same tiles")
	}
}
