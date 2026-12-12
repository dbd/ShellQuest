package grid

import (
	"math"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func constantGrid(width, height int, v uint64) *types.Grid[uint64] {
	g := types.NewGrid[uint64](width, height)
	for y := range height {
		for x := range width {
			g.Set(types.Pos{X: x, Y: y}, v)
		}
	}
	return g
}

func TestCombineUint64(t *testing.T) {
	tests := []struct {
		name    string
		values  []uint64
		weights []int
		want    uint64
	}{
		{"weighted average", []uint64{1000, 2000}, []int{1, 3}, 1750},
		{"max values do not overflow", []uint64{math.MaxUint64, math.MaxUint64}, []int{3, 5}, math.MaxUint64},
		{"near max rounds down", []uint64{math.MaxUint64, math.MaxUint64 - 1}, []int{1, 1}, math.MaxUint64 - 1},
		{"zero and negative weights ignored", []uint64{10, 99, 77}, []int{2, 0, -5}, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, height := 5, 3
			grids := make([]*types.Grid[uint64], len(tt.values))
			for i, v := range tt.values {
				grids[i] = constantGrid(width, height, v)
			}

			got := CombineUint64(grids, tt.weights)

			if got.Width != width || got.Height != height {
				t.Fatalf("size = %dx%d, want %dx%d", got.Width, got.Height, width, height)
			}
			if len(got.Cells) != width*height {
				t.Errorf("cells = %d, want %d", len(got.Cells), width*height)
			}
			for y := range height {
				for x := range width {
					p := types.Pos{X: x, Y: y}
					if v := got.Cell(p); v != tt.want {
						t.Errorf("cell %v = %d, want %d", p, v, tt.want)
					}
				}
			}
		})
	}
}
