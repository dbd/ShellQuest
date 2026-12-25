package types

type Grid[T any] struct {
	Width  int
	Height int
	Cells  map[Pos]T
}

func NewGrid[T any](width, height int) *Grid[T] {
	return &Grid[T]{
		Width:  width,
		Height: height,
		Cells:  make(map[Pos]T),
	}
}

func (g *Grid[T]) InBounds(p Pos) bool {
	return p.Y < g.Height && p.X < g.Width && p.Y >= 0 && p.X >= 0
}

func (g *Grid[T]) Set(p Pos, t T) {
	g.Cells[p] = t
}

func (g *Grid[T]) Cell(p Pos) T {
	return g.Cells[p]
}

// CellSlice returns all the cell values in row major order
func (g *Grid[T]) CellSlice() []T {
	s := []T{}
	for y := range g.Height {
		for x := range g.Width {
			s = append(s, g.Cells[Pos{X: x, Y: y}])
		}
	}
	return s
}
