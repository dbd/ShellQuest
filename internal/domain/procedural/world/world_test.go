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

func TestGenerate_OceanShareMatchesSeaLevel(t *testing.T) {
	for _, seaLevel := range []int{0, 300, 500, 800} {
		for seed := range uint64(5) {
			spec := testSpec(seed)
			spec.SeaLevel = seaLevel
			gw := generate(t, spec)

			ocean := 0
			for _, tile := range gw.World.Tiles {
				if tile.Biome == types.BiomeOcean {
					ocean++
				}
			}

			// Tiles tied with the cutoff stay land, so the count can fall
			// slightly short, but never over.
			want := len(gw.World.Tiles) * seaLevel / 1000
			if ocean > want || ocean < want-5 {
				t.Errorf("seed %d, sea level %d: %d ocean tiles, want %d", seed, seaLevel, ocean, want)
			}
		}
	}
}

func TestGenerate_SeaLevelOnlyChangesBiome(t *testing.T) {
	low, high := testSpec(42), testSpec(42)
	low.SeaLevel, high.SeaLevel = 200, 700
	lowTiles := generate(t, low).World.Tiles
	highTiles := generate(t, high).World.Tiles

	for p, want := range lowTiles {
		got := highTiles[p]
		got.Biome = want.Biome
		if got != want {
			t.Fatalf("tile %v = %+v at sea level 700, want %+v as at 200", p, got, want)
		}
	}
}
