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
	return p.Y <= g.Height && p.X <= g.Width
}
