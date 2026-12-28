package world

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

// oceanEdges gives each ocean pre-processor its tiles' distance from the
// forced edge, 0 being on it, and the map's size in that direction.
var oceanEdges = []struct {
	key      types.WorldGenerationPreProcessor
	distance func(w *world.World, p types.Pos) int
	size     func(w *world.World) int
}{
	{
		types.OceanNorth,
		func(w *world.World, p types.Pos) int { return p.Y },
		func(w *world.World) int { return w.Height },
	},
	{
		types.OceanEast,
		func(w *world.World, p types.Pos) int { return w.Width - 1 - p.X },
		func(w *world.World) int { return w.Width },
	},
	{
		types.OceanSouth,
		func(w *world.World, p types.Pos) int { return w.Height - 1 - p.Y },
		func(w *world.World) int { return w.Height },
	},
	{
		types.OceanWest,
		func(w *world.World, p types.Pos) int { return p.X },
		func(w *world.World) int { return w.Width },
	},
}

// landWorld runs one pre-processor on a world that starts as all land.
func landWorld(width, height int, key types.WorldGenerationPreProcessor, seed uint64) *world.World {
	w := world.New(width, height)
	for p := range w.Tiles {
		w.SetTileElevation(p, 10)
	}
	gw := GeneratedWorld{
		World:         w,
		Rng:           rand.NewSeeded(seed),
		PreProcessors: []types.WorldGenerationPreProcessor{key},
	}
	gw.preProcessors()
	return w
}

func TestPreProcessors_OceanFillsForcedEdge(t *testing.T) {
	sizes := []struct{ width, height int }{{60, 40}, {5, 5}}
	for _, edge := range oceanEdges {
		t.Run(string(edge.key), func(t *testing.T) {
			for _, size := range sizes {
				for seed := range uint64(5) {
					w := landWorld(size.width, size.height, edge.key, seed)

					if len(w.Tiles) != size.width*size.height {
						t.Errorf("%dx%d seed %d: %d tiles, want %d", size.width, size.height, seed, len(w.Tiles), size.width*size.height)
					}
					for p, tile := range w.Tiles {
						if edge.distance(w, p) != 0 {
							continue
						}
						if tile.Biome != types.BiomeOcean || tile.Elevation != 0 {
							t.Errorf("%dx%d seed %d: edge tile %+v isn't ocean at elevation 0", size.width, size.height, seed, tile)
						}
					}
				}
			}
		})
	}
}

func TestPreProcessors_OceanStaysWithinTenth(t *testing.T) {
	for _, edge := range oceanEdges {
		t.Run(string(edge.key), func(t *testing.T) {
			for seed := range uint64(5) {
				w := landWorld(60, 40, edge.key, seed)

				for p, tile := range w.Tiles {
					if edge.distance(w, p) < edge.size(w)/10 {
						continue
					}
					want := world.Tile{Pos: p, Elevation: 10, Biome: types.BiomeUnknown}
					if tile != want {
						t.Errorf("seed %d: tile past the limit = %+v, want %+v", seed, tile, want)
					}
				}
			}
		})
	}
}
