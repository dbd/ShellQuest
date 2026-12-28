package main

import (
	"bytes"
	"cmp"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
)

// A ramp is the colors a map runs through, from its lowest value to its
// highest, evenly spaced.
type ramp []color.RGBA

var (
	elevationRamp   = ramp{{38, 84, 50, 255}, {126, 158, 84, 255}, {176, 150, 104, 255}, {122, 98, 82, 255}, {245, 245, 245, 255}}
	moistureRamp    = ramp{{214, 184, 120, 255}, {120, 170, 110, 255}, {20, 90, 100, 255}}
	temperatureRamp = ramp{{60, 90, 190, 255}, {235, 230, 215, 255}, {200, 60, 40, 255}}
	oceanRamp       = ramp{{14, 34, 84, 255}, {62, 124, 190, 255}}
)

var biomeColors = map[types.BiomeKind]color.RGBA{
	types.BiomeOcean:      {24, 58, 120, 255},
	types.BiomeLake:       {84, 168, 226, 255},
	types.BiomeMountain:   {112, 104, 104, 255},
	types.BiomeGlacier:    {236, 246, 252, 255},
	types.BiomeTundra:     {172, 180, 184, 255},
	types.BiomeTaiga:      {70, 128, 118, 255},
	types.BiomeDesert:     {232, 196, 108, 255},
	types.BiomeSavanna:    {190, 148, 58, 255},
	types.BiomeGrassland:  {146, 190, 88, 255},
	types.BiomeForest:     {46, 122, 54, 255},
	types.BiomeDarkForest: {18, 56, 34, 255},
	types.BiomeJungle:     {20, 176, 92, 255},
	types.BiomeSwamp:      {104, 98, 44, 255},
	types.BiomeCoast:      {250, 230, 178, 255},
	types.BiomeBriar:      {142, 60, 110, 255},
}

// missingColor marks a biome that has no color in biomeColors yet.
var missingColor = color.RGBA{255, 0, 255, 255}

func elevationOf(t world.Tile) uint64   { return t.Elevation }
func moistureOf(t world.Tile) uint64    { return t.Moisture }
func temperatureOf(t world.Tile) uint64 { return t.Temperature }

// at returns the color v of the way from low to high.
func (r ramp) at(v, low, high uint64) color.RGBA {
	if high <= low || v <= low {
		return r[0]
	}
	if v >= high {
		return r[len(r)-1]
	}
	f := float64(v-low) / float64(high-low) * float64(len(r)-1)
	i := min(int(f), len(r)-2)
	f -= float64(i)
	mix := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*f) }
	a, b := r[i], r[i+1]
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

// drawMap draws one pixel per tile as a PNG. With showOcean, ocean and lakes are
// drawn by depth in blue, and the ramp covers only the land.
func drawMap(w *world.World, r ramp, showOcean bool, value func(world.Tile) uint64) ([]byte, error) {
	isOcean := func(t world.Tile) bool { return showOcean && slices.Contains(types.BiomesWater, t.Biome) }

	low, high := uint64(math.MaxUint64), uint64(0)
	seaLow, seaHigh := uint64(math.MaxUint64), uint64(0)
	for _, t := range w.Tiles {
		// Forced ocean edges have elevation 0, far below any noise, so
		// counting them would squeeze the other values together.
		if isOcean(t) && t.Elevation != 0 {
			seaLow = min(seaLow, t.Elevation)
			seaHigh = max(seaHigh, t.Elevation)
		}
		if v := value(t); !isOcean(t) && v != 0 {
			low = min(low, v)
			high = max(high, v)
		}
	}

	return encodeMap(w, func(t world.Tile) color.RGBA {
		if isOcean(t) {
			return oceanRamp.at(t.Elevation, seaLow, seaHigh)
		}
		return r.at(value(t), low, high)
	})
}

// drawBiomes draws one pixel per tile as a PNG, in its biome's color.
func drawBiomes(w *world.World) ([]byte, error) {
	return encodeMap(w, func(t world.Tile) color.RGBA { return biomeColor(t.Biome) })
}

func biomeColor(kind types.BiomeKind) color.RGBA {
	if c, ok := biomeColors[kind]; ok {
		return c
	}
	return missingColor
}

// A legendEntry is one biome on the map: its color as CSS, and its share of the
// tiles.
type legendEntry struct {
	Name  string
	Color string
	Mille int
}

// biomeLegend lists the biomes on the map, the most common first.
func biomeLegend(w *world.World) []legendEntry {
	counts := make(map[types.BiomeKind]int)
	for _, t := range w.Tiles {
		counts[t.Biome]++
	}
	kinds := slices.SortedFunc(maps.Keys(counts), func(a, b types.BiomeKind) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	legend := make([]legendEntry, 0, len(kinds))
	for _, kind := range kinds {
		c := biomeColor(kind)
		legend = append(legend, legendEntry{
			Name:  strings.ReplaceAll(strings.TrimPrefix(string(kind), "biome."), "_", " "),
			Color: fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B),
			Mille: counts[kind] * 1000 / len(w.Tiles),
		})
	}
	return legend
}

func encodeMap(w *world.World, colorOf func(world.Tile) color.RGBA) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, w.Width, w.Height))
	for y := range w.Height {
		for x := range w.Width {
			img.SetRGBA(x, y, colorOf(w.Tiles[types.Pos{X: x, Y: y}]))
		}
	}
	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	return buf.Bytes(), err
}
