package gridgen

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/procedural/grid"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func perlinLayer(scale, octaves int) types.GridLayer {
	return types.GridLayer{Kind: types.GeneratorPerlin, Scale: scale, Octaves: octaves, Persistence: 500}
}

func perlin(width, height int, seed uint64, layer types.GridLayer) *types.Grid[uint64] {
	return Perlin(types.NewGrid[uint64](width, height), layer, rand.NewSeeded(seed))
}

func sameGrid[T comparable](a, b *types.Grid[T]) bool {
	for y := range a.Height {
		for x := range a.Width {
			p := types.Pos{X: x, Y: y}
			if a.Cell(p) != b.Cell(p) {
				return false
			}
		}
	}
	return true
}

func absDiff(a, b uint64) uint64 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestPerlin_Pinned(t *testing.T) {
	g := perlin(40, 25, 42, perlinLayer(16, 1))

	tests := []struct {
		pos  types.Pos
		want uint64
	}{
		{types.Pos{X: 0, Y: 0}, 5205457481798516736},
		{types.Pos{X: 7, Y: 3}, 4680964047070298112},
		{types.Pos{X: 20, Y: 12}, 4542337621040300032},
		{types.Pos{X: 39, Y: 24}, 3793930842338754560},
	}
	for _, tt := range tests {
		if got := g.Cell(tt.pos); got != tt.want {
			t.Errorf("cell %v = %d, want %d", tt.pos, got, tt.want)
		}
	}
}

func TestPerlin_FillsEveryTile(t *testing.T) {
	width, height := 40, 25
	g := perlin(width, height, 42, perlinLayer(16, 3))

	if len(g.Cells) != width*height {
		t.Errorf("cells = %d, want %d", len(g.Cells), width*height)
	}
	for y := range height {
		for x := range width {
			p := types.Pos{X: x, Y: y}
			if _, ok := g.Cells[p]; !ok {
				t.Errorf("cell %v not set", p)
			}
		}
	}
}

func TestPerlin_Deterministic(t *testing.T) {
	layer := perlinLayer(16, 3)
	a := perlin(40, 25, 42, layer)
	b := perlin(40, 25, 42, layer)
	c := perlin(40, 25, 43, layer)

	if !sameGrid(a, b) {
		t.Error("same seed gave different grids")
	}
	if sameGrid(a, c) {
		t.Error("different seeds gave the same grid")
	}
}

func TestPerlin_OctavesChangeResult(t *testing.T) {
	one := perlin(40, 25, 42, perlinLayer(16, 1))
	three := perlin(40, 25, 42, perlinLayer(16, 3))

	if sameGrid(one, three) {
		t.Error("three octaves gave the same grid as one; later octaves add nothing")
	}
}

func TestPerlin_Smooth(t *testing.T) {
	cell := 16
	g := perlin(64, 64, 42, perlinLayer(cell, 1))

	var near, far uint64
	n := 0
	for y := range g.Height {
		for x := range g.Width - cell {
			p := types.Pos{X: x, Y: y}
			// Shifted down so the sums can't overflow uint64.
			near += absDiff(g.Cell(p), g.Cell(types.Pos{X: x + 1, Y: y})) >> 20
			far += absDiff(g.Cell(p), g.Cell(types.Pos{X: x + cell, Y: y})) >> 20
			n++
		}
	}
	if near >= far {
		t.Errorf("neighbouring tiles differ by %d on average, tiles a cell apart by %d; want neighbours closer", near/uint64(n), far/uint64(n))
	}
}

func TestPerlin_CombinedLayersDiffer(t *testing.T) {
	layer := perlinLayer(16, 2)
	a := perlin(40, 25, 42, layer)
	b := perlin(40, 25, 43, layer)

	combined := grid.CombineUint64([]*types.Grid[uint64]{a, b}, []int{1, 1})

	if sameGrid(combined, a) {
		t.Error("combined grid equals the first layer")
	}
	if sameGrid(combined, b) {
		t.Error("combined grid equals the second layer")
	}
}
