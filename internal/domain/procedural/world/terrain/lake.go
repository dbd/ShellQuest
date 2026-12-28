package terrain

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
)

func UpdateLakes(w *world.World) {
	for i, s := range w.Spaces {
		if s.Biome != types.BiomeOcean {
			continue
		}
		if slices.ContainsFunc(s.Tiles, func(p types.Pos) bool {
			return p.X == 0 || p.X == w.Width-1 || p.Y == 0 || p.Y == w.Height-1
		}) {
			// touch one of the borders
			continue
		}
		w.SetSpaceBiome(i, types.BiomeLake)
	}
}
