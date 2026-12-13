package gridgen

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func TestCellularAutomata_Borders(t *testing.T) {
	g := CellularAutomata(types.NewGrid[bool](20, 20), types.GridLayer{FillRatio: 400, Iterations: 2}, rand.NewSeeded(42))

	for x := 0; x < g.Width; x++ {
		if !g.Cell(types.Pos{X: x, Y: 0}) {
			t.Errorf("top border at x=%d is not solid", x)
		}
		if !g.Cell(types.Pos{X: x, Y: g.Height - 1}) {
			t.Errorf("bottom border at x=%d is not solid", x)
		}
	}
	for y := 0; y < g.Height; y++ {
		if !g.Cell(types.Pos{X: 0, Y: y}) {
			t.Errorf("left border at y=%d is not solid", y)
		}
		if !g.Cell(types.Pos{X: g.Width - 1, Y: y}) {
			t.Errorf("right border at y=%d is not solid", y)
		}
	}
}

func TestCellularAutomata_Dimensions(t *testing.T) {
	g := CellularAutomata(types.NewGrid[bool](15, 12), types.GridLayer{FillRatio: 300, Iterations: 1}, rand.NewSeeded(42))

	if g.Width != 15 || g.Height != 12 {
		t.Errorf("dimensions: want 15x12, got %dx%d", g.Width, g.Height)
	}
	for pos := range g.Cells {
		if !g.InBounds(pos) {
			t.Errorf("cell %v is outside the grid", pos)
		}
	}
}

func TestCellularAutomata_NoIterations(t *testing.T) {
	g := CellularAutomata(types.NewGrid[bool](20, 20), types.GridLayer{FillRatio: 400, Iterations: 0}, rand.NewSeeded(42))

	solid := 0
	for _, s := range g.Cells {
		if s {
			solid++
		}
	}
	border := 2*20 + 2*18
	fill := 20 * 20 * 400 / 1000
	if solid != border+fill {
		t.Errorf("solid cells: want %d (border %d + fill %d), got %d", border+fill, border, fill, solid)
	}
}
