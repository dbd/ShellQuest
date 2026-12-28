package grid

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// wallGrid builds a grid from rows, where # is true.
func wallGrid(rows ...string) *types.Grid[bool] {
	g := types.NewGrid[bool](len(rows[0]), len(rows))
	for y, row := range rows {
		for x, c := range row {
			g.Set(types.Pos{X: x, Y: y}, c == '#')
		}
	}
	return g
}

func TestFloodFill(t *testing.T) {
	tests := []struct {
		name string
		grid *types.Grid[bool]
		want int
	}{
		{"stops at the edge of the grid", wallGrid("...", "..."), 6},
		{"stops at another value", wallGrid("..#.", "..#."), 4},
		{"crosses corners", wallGrid("..##", "..##", "##..", "##.."), 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			visited := make(map[types.Pos]bool)
			tiles := FloodFill(tt.grid, types.Pos{X: 0, Y: 0}, visited)

			if len(tiles) != tt.want || len(visited) != tt.want {
				t.Errorf("%d tiles and %d visited, want %d", len(tiles), len(visited), tt.want)
			}
			for _, p := range tiles {
				if !tt.grid.InBounds(p) || tt.grid.Cell(p) {
					t.Errorf("filled %v, which isn't open", p)
				}
			}
		})
	}
}

func TestEdgeDistances(t *testing.T) {
	// The left side is against the grid's edge, the rest against walls.
	g := wallGrid(
		"######",
		".....#",
		".....#",
		".....#",
		".....#",
		".....#",
		"######",
	)
	want := []string{
		"11111",
		"12221",
		"12321",
		"12221",
		"11111",
	}
	tiles := FloodFill(g, types.Pos{X: 0, Y: 1}, make(map[types.Pos]bool))

	distances, centers := EdgeDistances(g, tiles)

	if len(distances) != 25 {
		t.Errorf("%d distances, want 25", len(distances))
	}
	for y, row := range want {
		for x, c := range row {
			p := types.Pos{X: x, Y: y + 1}
			if got := distances[p]; got != int(c-'0') {
				t.Errorf("distance at %v = %d, want %c", p, got, c)
			}
		}
	}
	if len(centers) != 1 || centers[0] != (types.Pos{X: 2, Y: 3}) {
		t.Errorf("centers = %v, want only {2 3}", centers)
	}
}
