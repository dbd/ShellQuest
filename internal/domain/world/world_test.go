package world

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestNew_SetsEveryTile(t *testing.T) {
	width, height := 5, 3
	w := New(width, height)

	if w.Width != width || w.Height != height {
		t.Errorf("size = %dx%d, want %dx%d", w.Width, w.Height, width, height)
	}
	if len(w.Tiles) != width*height {
		t.Errorf("tiles = %d, want %d", len(w.Tiles), width*height)
	}
	for y := range height {
		for x := range width {
			p := types.Pos{X: x, Y: y}
			want := Tile{Pos: p, Biome: types.BiomeUnknown}
			if got := w.Tiles[p]; got != want {
				t.Errorf("tile %v = %+v, want %+v", p, got, want)
			}
		}
	}
}

func TestSetOcean_KeepsMoistureAndTemperature(t *testing.T) {
	w := New(3, 3)
	p := types.Pos{X: 1, Y: 2}
	w.SetTileElevation(p, 10)
	w.SetTileMoisture(p, 20)
	w.SetTileTemperature(p, 30)

	w.SetTileOcean(p)

	want := Tile{Pos: p, Elevation: 0, Moisture: 20, Temperature: 30, Biome: types.BiomeOcean}
	if got := w.Tiles[p]; got != want {
		t.Errorf("tile = %+v, want %+v", got, want)
	}
}
