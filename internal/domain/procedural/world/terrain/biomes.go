package terrain

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

var (
	biomes = []types.Biome{
		{
			Kind:    types.BiomeGrassland,
			Default: true,
		},
		{
			Kind:      types.BiomeMountain,
			Elevation: types.Range{Min: 540, Max: 1000},
		},
		{
			Kind:        types.BiomeGlacier,
			Moisture:    types.Range{Min: 490, Max: 1000},
			Temperature: types.Range{Min: 0, Max: 460},
		},
		{
			Kind:        types.BiomeTundra,
			Temperature: types.Range{Min: 0, Max: 467},
		},
		{
			Kind:        types.BiomeTaiga,
			Moisture:    types.Range{Min: 490, Max: 1000},
			Temperature: types.Range{Min: 467, Max: 480},
		},
		{
			Kind:        types.BiomeDesert,
			Moisture:    types.Range{Min: 0, Max: 460},
			Temperature: types.Range{Min: 490, Max: 1000},
		},
		{
			Kind:        types.BiomeSavanna,
			Moisture:    types.Range{Min: 460, Max: 485},
			Temperature: types.Range{Min: 500, Max: 1000},
		},
		{
			Kind:      types.BiomeSwamp,
			Elevation: types.Range{Min: 0, Max: 494},
			Moisture:  types.Range{Min: 525, Max: 1000},
		},
		{
			Kind:        types.BiomeJungle,
			Moisture:    types.Range{Min: 515, Max: 1000},
			Temperature: types.Range{Min: 508, Max: 1000},
		},
		{
			Kind:     types.BiomeForest,
			Moisture: types.Range{Min: 505, Max: 1000},
		},
		{
			Kind:      types.BiomeCoast,
			Neighbors: []types.BiomeKind{types.BiomeOcean},
			Distance:  types.Range{Min: 0, Max: 2},
			Chance:    900,
		},
		{
			Kind:      types.BiomeCoast,
			Neighbors: []types.BiomeKind{types.BiomeLake},
			Distance:  types.Range{Min: 0, Max: 1},
			Chance:    600,
		},
		{
			Kind:     types.BiomeDarkForest,
			Moisture: types.Range{Min: 505, Max: 1000},
			From:     types.BiomeForest,
			Size:     types.Range{Min: 0, Max: 100},
			Chance:   400,
		},
		{
			Kind:      types.BiomeBriar,
			Neighbors: []types.BiomeKind{types.BiomeDarkForest},
			Distance:  types.Range{Min: 0, Max: 1},
			Chance:    900,
		},
	}
)

func SetTileBiomes(w *world.World) {
	for y := range w.Height {
		for x := range w.Width {
			p := types.Pos{X: x, Y: y}
			if w.TileBiome(p) == types.BiomeOcean {
				continue
			}
			w.SetTileBiome(p, biomeForTile(w.Tiles[p]))
		}
	}
}

func SetSpaceBiomes(w *world.World, rng rand.RNG) {
	for _, b := range biomes {
		for si, s := range w.Spaces {
			if !slices.Contains(b.Neighbors, s.Biome) && b.From != s.Biome {
				continue
			}
			sp := len(s.Tiles) * 1000 / (w.Height * w.Width)
			if !b.Size.Contains(sp) {
				continue
			}
			if b.Distance.Max > 0 || b.Distance.Min > 0 {
				nt := neighborTiles(w, s, b.Distance.Max)
				for y := range w.Height {
					for x := range w.Width {
						p := types.Pos{X: x, Y: y}
						if d, ok := nt[p]; !ok || d == 0 {
							continue
						}
						if b.Chance > 0 && rng.Intn(1000) < b.Chance {
							w.SetTileBiome(p, b.Kind)
						} else if b.Chance == 0 {
							w.SetTileBiome(p, b.Kind)
						}
					}
				}
			} else if b.Chance > 0 && rng.Intn(1000) < b.Chance {
				w.SetSpaceBiome(si, b.Kind)
			} else if b.Chance == 0 {
				w.SetSpaceBiome(si, b.Kind)
			}
		}
	}
}

func biomeForTile(tile world.Tile) types.BiomeKind {
	def := types.BiomeUnknown
	e := int(tile.Elevation / (1 << 63 / 1000))
	m := int(tile.Moisture / (1 << 63 / 1000))
	t := int(tile.Temperature / (1 << 63 / 1000))
	for _, b := range biomes {
		if b.Default {
			def = b.Kind
			continue
		}
		if b.Chance > 0 ||
			b.Distance.Max > 0 ||
			b.Distance.Min > 0 ||
			b.Size.Max > 0 ||
			b.Size.Min > 0 {
			continue
		}
		if b.Elevation.Contains(e) &&
			b.Moisture.Contains(m) &&
			b.Temperature.Contains(t) {
			return b.Kind
		}
	}
	return def
}

func neighborTiles(w *world.World, s world.Space, limit int) map[types.Pos]int {
	distances := make(map[types.Pos]int)
	q := []types.Pos{}
	for p, d := range s.WallDistances {
		if d == 1 {
			q = append(q, p)
		}
		distances[p] = 0
	}
	for i := 0; i < len(q); i++ {
		d := distances[q[i]]
		if d == limit {
			continue
		}
		for _, n := range q[i].Adjacent8() {
			if _, ok := w.Tiles[n]; !ok {
				continue
			}
			if _, seen := distances[n]; !seen {
				distances[n] = d + 1
				q = append(q, n)
			}
		}
	}
	return distances
}
