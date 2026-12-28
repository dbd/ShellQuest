package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"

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

	img := image.NewRGBA(image.Rect(0, 0, w.Width, w.Height))
	for y := range w.Height {
		for x := range w.Width {
			t := w.Tiles[types.Pos{X: x, Y: y}]
			c := r.at(value(t), low, high)
			if isOcean(t) {
				c = oceanRamp.at(t.Elevation, seaLow, seaHigh)
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	return buf.Bytes(), err
}
