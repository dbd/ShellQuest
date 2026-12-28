package terrain

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
)

func TestUpdateLakes_OnlyEnclosedOceanBecomesLake(t *testing.T) {
	tests := []struct {
		name  string
		biome types.BiomeKind
		tiles []types.Pos
		want  types.BiomeKind
	}{
		{"enclosed ocean", types.BiomeOcean, []types.Pos{{X: 1, Y: 1}, {X: 2, Y: 1}}, types.BiomeLake},
		{"ocean on the north edge", types.BiomeOcean, []types.Pos{{X: 1, Y: 1}, {X: 1, Y: 0}}, types.BiomeOcean},
		{"ocean on the east edge", types.BiomeOcean, []types.Pos{{X: 3, Y: 1}, {X: 4, Y: 1}}, types.BiomeOcean},
		{"ocean on the south edge", types.BiomeOcean, []types.Pos{{X: 1, Y: 2}, {X: 1, Y: 3}}, types.BiomeOcean},
		{"ocean on the west edge", types.BiomeOcean, []types.Pos{{X: 1, Y: 1}, {X: 0, Y: 1}}, types.BiomeOcean},
		{"enclosed land", types.BiomeForest, []types.Pos{{X: 1, Y: 1}}, types.BiomeForest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := world.New(5, 4)
			w.Spaces = []world.Space{{Biome: tt.biome, Tiles: tt.tiles}}
			for _, p := range tt.tiles {
				w.SetTileBiome(p, tt.biome)
			}

			UpdateLakes(w)

			if got := w.Spaces[0].Biome; got != tt.want {
				t.Errorf("space is %s, want %s", got, tt.want)
			}
			for _, p := range tt.tiles {
				if got := w.TileBiome(p); got != tt.want {
					t.Errorf("tile %v is %s, want %s", p, got, tt.want)
				}
			}
		})
	}
}
