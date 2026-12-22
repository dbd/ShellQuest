package gridgen

import (
	"fmt"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func jitteredPoints(width, height, cell int, seed uint64) *types.Grid[int] {
	return JitteredPoints(types.NewGrid[int](width, height), types.GridLayer{Scale: cell}, rand.NewSeeded(seed))
}

func TestJitteredPoints_NumbersEveryCell(t *testing.T) {
	tests := []struct {
		name                string
		width, height, cell int
	}{
		{"one tile left over", 9, 9, 2},
		{"exact multiple", 8, 8, 2},
		{"three tiles left over", 11, 11, 4},
		{"not square", 40, 25, 16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := jitteredPoints(tt.width, tt.height, tt.cell, 42)

			if len(g.Cells) != tt.width*tt.height {
				t.Errorf("tiles set = %d, want %d", len(g.Cells), tt.width*tt.height)
			}
			for p := range g.Cells {
				if !g.InBounds(p) {
					t.Errorf("tile %v is out of bounds", p)
				}
			}
			for top := 0; top < tt.height; top += tt.cell {
				for left := 0; left < tt.width; left += tt.cell {
					w := min(tt.cell, tt.width-left)
					h := min(tt.cell, tt.height-top)
					checkCell(t, g, types.Pos{X: left, Y: top}, w, h)
				}
			}
		})
	}
}

// checkCell fails unless the cell's tiles hold each of 0..n-1 exactly once.
func checkCell(t *testing.T, g *types.Grid[int], corner types.Pos, width, height int) {
	t.Helper()
	n := width * height
	seen := make(map[int]bool, n)
	for y := range height {
		for x := range width {
			p := types.Pos{X: corner.X + x, Y: corner.Y + y}
			v, ok := g.Cells[p]
			switch {
			case !ok:
				t.Errorf("cell at %v: tile %v not set", corner, p)
			case v < 0 || v >= n:
				t.Errorf("cell at %v: tile %v = %d, want 0..%d", corner, p, v, n-1)
			case seen[v]:
				t.Errorf("cell at %v: %d is used twice", corner, v)
			}
			seen[v] = true
		}
	}
}

func TestJitteredPoints_Deterministic(t *testing.T) {
	a := jitteredPoints(40, 25, 4, 42)
	b := jitteredPoints(40, 25, 4, 42)
	c := jitteredPoints(40, 25, 4, 43)

	if !sameGrid(a, b) {
		t.Error("same seed gave different grids")
	}
	if sameGrid(a, c) {
		t.Error("different seeds gave the same grid")
	}
}

func TestJitteredPoints_CellOrderDoesNotMatter(t *testing.T) {
	width, height, cell := 11, 9, 4
	reversed := types.NewGrid[int](width, height)
	for top := (height - 1) / cell * cell; top >= 0; top -= cell {
		for left := (width - 1) / cell * cell; left >= 0; left -= cell {
			w := min(cell, width-left)
			h := min(cell, height-top)
			for i, p := range cellPoints(42, types.Pos{X: left, Y: top}, w, h) {
				reversed.Set(p, i)
			}
		}
	}

	if !sameGrid(jitteredPoints(width, height, cell, 42), reversed) {
		t.Error("visiting the cells in reverse order gave a different grid")
	}
}

// Three tiles have 6 possible orders. A biased shuffle, such as one that picks
// from all n tiles on every swap, makes some orders more common than others.
func TestCellPoints_OrdersEquallyLikely(t *testing.T) {
	seeds := 60000
	counts := make(map[string]int)
	for seed := range uint64(seeds) {
		counts[fmt.Sprint(cellPoints(seed, types.Pos{X: 4, Y: 6}, 3, 1))]++
	}

	if len(counts) != 6 {
		t.Errorf("orders seen = %d, want 6", len(counts))
	}
	want := seeds / 6
	for order, got := range counts {
		if got < want*95/100 || got > want*105/100 {
			t.Errorf("order %s came up %d times, want within 5%% of %d", order, got, want)
		}
	}
}
