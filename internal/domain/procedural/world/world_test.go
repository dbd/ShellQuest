package world

import (
	"maps"
	"slices"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func testSpec() types.WorldGenerationSpec {
	return types.WorldGenerationSpec{
		Width:  40,
		Height: 25,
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

func generate(t *testing.T, spec types.WorldGenerationSpec, seed uint64) GeneratedWorld {
	t.Helper()
	g := Generator{Spec: spec, Rng: rand.NewSeeded(seed)}
	gw, err := g.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return gw
}

func TestGenerate_WorldIsSpecSize(t *testing.T) {
	spec := testSpec()
	gw := generate(t, spec, 42)

	if gw.World.Width != spec.Width || gw.World.Height != spec.Height {
		t.Errorf("size = %dx%d, want %dx%d", gw.World.Width, gw.World.Height, spec.Width, spec.Height)
	}
}

func TestGenerate_SeedDecidesTiles(t *testing.T) {
	first := generate(t, testSpec(), 42)
	again := generate(t, testSpec(), 42)
	other := generate(t, testSpec(), 43)

	if !maps.Equal(first.World.Tiles, again.World.Tiles) {
		t.Error("the same seed gave different tiles")
	}
	if maps.Equal(first.World.Tiles, other.World.Tiles) {
		t.Error("different seeds gave the same tiles")
	}
}

func TestGenerate_WaterShareMatchesSeaLevel(t *testing.T) {
	for _, seaLevel := range []int{0, 300, 500, 800} {
		for seed := range uint64(5) {
			spec := testSpec()
			spec.SeaLevel = seaLevel
			gw := generate(t, spec, seed)

			water := 0
			for _, tile := range gw.World.Tiles {
				if slices.Contains(types.BiomesWater, tile.Biome) {
					water++
				}
			}

			// Tiles tied with the cutoff stay land, so the count can fall
			// slightly short, but never over.
			want := len(gw.World.Tiles) * seaLevel / 1000
			if water > want || water < want-5 {
				t.Errorf("seed %d, sea level %d: %d water tiles, want %d", seed, seaLevel, water, want)
			}
		}
	}
}

func TestGenerate_EveryTileIsInOneSpace(t *testing.T) {
	spec := testSpec()
	spec.SeaLevel = 300
	w := generate(t, spec, 4).World // seed 4 has lakes

	seen := make(map[types.Pos]int)
	for _, s := range w.Spaces {
		for _, p := range s.Tiles {
			seen[p]++
			if got := w.TileBiome(p); got != s.Biome {
				t.Errorf("tile %v is %s in a %s space", p, got, s.Biome)
			}
		}
	}
	for p := range w.Tiles {
		if seen[p] != 1 {
			t.Errorf("tile %v is in %d spaces, want 1", p, seen[p])
		}
	}
}

func TestGenerate_SeaLevelOnlyChangesBiome(t *testing.T) {
	low, high := testSpec(), testSpec()
	low.SeaLevel, high.SeaLevel = 200, 700
	lowTiles := generate(t, low, 42).World.Tiles
	highTiles := generate(t, high, 42).World.Tiles

	for p, want := range lowTiles {
		got := highTiles[p]
		got.Biome = want.Biome
		if got != want {
			t.Fatalf("tile %v = %+v at sea level 700, want %+v as at 200", p, got, want)
		}
	}
}
