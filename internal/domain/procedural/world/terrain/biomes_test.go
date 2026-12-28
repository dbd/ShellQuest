package terrain

import (
	"slices"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

const perMille = 1 << 63 / 1000

func climateWorld(elevation, moisture, temperature uint64) *world.World {
	w := world.New(1, 1)
	w.SetTileElevation(types.Pos{}, elevation*perMille)
	w.SetTileMoisture(types.Pos{}, moisture*perMille)
	w.SetTileTemperature(types.Pos{}, temperature*perMille)
	return w
}

func TestSetTileBiomes_ClimateDecidesBiome(t *testing.T) {
	tests := []struct {
		name                             string
		elevation, moisture, temperature uint64
		want                             types.BiomeKind
	}{
		{"high", 600, 495, 495, types.BiomeMountain},
		{"high, cold and wet", 600, 530, 450, types.BiomeMountain},
		{"very cold and damp", 510, 500, 450, types.BiomeGlacier},
		{"very cold and dry", 510, 450, 450, types.BiomeTundra},
		{"cool and damp", 510, 500, 475, types.BiomeTaiga},
		{"warm and very dry", 510, 440, 510, types.BiomeDesert},
		{"warm and dry", 510, 470, 510, types.BiomeSavanna},
		{"low and wet", 490, 530, 490, types.BiomeSwamp},
		{"low, hot and wet", 490, 530, 520, types.BiomeSwamp},
		{"hot and wet", 510, 530, 520, types.BiomeJungle},
		{"mild and wet", 510, 530, 490, types.BiomeForest},
		{"no rule matches", 510, 495, 490, types.BiomeGrassland},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := climateWorld(tt.elevation, tt.moisture, tt.temperature)

			SetTileBiomes(w)

			if got := w.TileBiome(types.Pos{}); got != tt.want {
				t.Errorf("biome = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestSetTileBiomes_KeepsOcean(t *testing.T) {
	w := climateWorld(600, 495, 495)
	w.SetTileBiome(types.Pos{}, types.BiomeOcean)

	SetTileBiomes(w)

	if got := w.TileBiome(types.Pos{}); got != types.BiomeOcean {
		t.Errorf("biome = %s, want %s", got, types.BiomeOcean)
	}
}

// rowWorld is one tile high, with a space for each run of the same biome.
func rowWorld(row []types.BiomeKind) *world.World {
	w := world.New(len(row), 1)
	for x, kind := range row {
		p := types.Pos{X: x}
		w.SetTileBiome(p, kind)
		if x == 0 || row[x-1] != kind {
			w.Spaces = append(w.Spaces, world.Space{
				ID:            len(w.Spaces),
				Biome:         kind,
				WallDistances: make(map[types.Pos]int),
			})
		}
		s := &w.Spaces[len(w.Spaces)-1]
		s.Tiles = append(s.Tiles, p)
		s.WallDistances[p] = 1 // every tile is on the map's edge
	}
	return w
}

func TestSetSpaceBiomes(t *testing.T) {
	const (
		ocean  = types.BiomeOcean
		lake   = types.BiomeLake
		coast  = types.BiomeCoast
		grass  = types.BiomeGrassland
		forest = types.BiomeForest
		dark   = types.BiomeDarkForest
		briar  = types.BiomeBriar
	)
	tests := []struct {
		name string
		roll int
		row  []types.BiomeKind
		want []types.BiomeKind
	}{
		{
			"ocean gets a coast two tiles wide", 899,
			[]types.BiomeKind{ocean, ocean, grass, grass, grass, grass},
			[]types.BiomeKind{ocean, ocean, coast, coast, grass, grass},
		},
		{
			"lake shore that passes its roll", 599,
			[]types.BiomeKind{grass, grass, lake, lake, grass, grass},
			[]types.BiomeKind{grass, coast, lake, lake, coast, grass},
		},
		{
			"lake shore that fails its roll", 600,
			[]types.BiomeKind{grass, grass, lake, lake, grass, grass},
			[]types.BiomeKind{grass, grass, lake, lake, grass, grass},
		},
		{
			"forest that passes its roll turns dark, ringed by briar", 399,
			[]types.BiomeKind{grass, grass, forest, forest, grass, grass},
			[]types.BiomeKind{grass, briar, dark, dark, briar, grass},
		},
		{
			"forest that fails its roll", 400,
			[]types.BiomeKind{grass, grass, forest, forest, grass, grass},
			[]types.BiomeKind{grass, grass, forest, forest, grass, grass},
		},
		{
			"forest over a tenth of the map stays forest", 399,
			[]types.BiomeKind{grass, grass, forest, forest, forest, grass},
			[]types.BiomeKind{grass, grass, forest, forest, forest, grass},
		},
		{
			"dark forest covers the coast", 399,
			[]types.BiomeKind{ocean, grass, forest, forest, grass, grass},
			[]types.BiomeKind{ocean, briar, dark, dark, briar, grass},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Sizes are a share of the map, so grass fills every row to 20 tiles.
			fill := slices.Repeat([]types.BiomeKind{grass}, 20-len(tt.row))
			row, want := slices.Concat(tt.row, fill), slices.Concat(tt.want, fill)
			w := rowWorld(row)

			SetSpaceBiomes(w, rand.NewFixed(tt.roll))

			got := make([]types.BiomeKind, len(row))
			for x := range got {
				got[x] = w.TileBiome(types.Pos{X: x})
			}
			if !slices.Equal(got, want) {
				t.Errorf("row = %v, want %v", got, want)
			}
		})
	}
}
