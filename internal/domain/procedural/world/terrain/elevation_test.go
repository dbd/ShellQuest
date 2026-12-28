package terrain

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func TestSeaLevel_OceanShareMatches(t *testing.T) {
	for _, seaLevel := range []int{0, 300, 500, 800} {
		for seed := range uint64(5) {
			spec := types.WorldGenerationSpec{
				Elevation: []types.GridLayer{
					{Kind: types.GeneratorPerlin, Scale: 16, Weight: 1, Octaves: 3, Persistence: 500},
				},
				SeaLevel: seaLevel,
			}
			w := world.New(40, 25)
			Elevation(w, spec, rand.NewSeeded(seed))

			SeaLevel(w, spec)

			ocean := 0
			for _, tile := range w.Tiles {
				if tile.Biome == types.BiomeOcean {
					ocean++
				}
			}

			// Tiles tied with the cutoff stay land, so the count can fall
			// slightly short, but never over.
			want := len(w.Tiles) * seaLevel / 1000
			if ocean > want || ocean < want-5 {
				t.Errorf("seed %d, sea level %d: %d ocean tiles, want %d", seed, seaLevel, ocean, want)
			}
		}
	}
}
