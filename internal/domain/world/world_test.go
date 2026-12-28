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

func TestNeighbors_ForestBesideTheSea(t *testing.T) {
	w := New(3, 3)
	for p := range w.Tiles {
		w.SetTileBiome(p, types.BiomeForest)
	}
	for y := range 3 {
		w.SetTileOcean(types.Pos{X: 2, Y: y})
	}
	p := types.Pos{X: 1, Y: 1}

	ns := w.Neighbors(p)

	if got := w.TileBiome(p); got != types.BiomeForest {
		t.Errorf("tile is %s, want %s", got, types.BiomeForest)
	}
	if len(ns) != 8 {
		t.Fatalf("got %d neighbors, want 8", len(ns))
	}
	for _, n := range ns {
		want := types.BiomeForest
		if n.Pos.X == 2 {
			want = types.BiomeOcean
		}
		if n.Biome != want {
			t.Errorf("neighbor %v is %s, want %s", n.Pos, n.Biome, want)
		}
	}
}

func TestNeighbors_OffTheMapIsUnknown(t *testing.T) {
	w := New(3, 3)
	for p := range w.Tiles {
		w.SetTileBiome(p, types.BiomeForest)
	}

	ns := w.Neighbors(types.Pos{X: 0, Y: 0})

	if len(ns) != 8 {
		t.Fatalf("got %d neighbors, want 8", len(ns))
	}
	for _, n := range ns {
		want := types.BiomeForest
		if n.Pos.X < 0 || n.Pos.Y < 0 {
			want = types.BiomeUnknown
		}
		if n.Biome != want {
			t.Errorf("neighbor %v is %s, want %s", n.Pos, n.Biome, want)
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
