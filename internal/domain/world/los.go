package world

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (w *World) HasLineOfSight(from, to types.Pos) bool {
	if !w.InBounds(from) || !w.InBounds(to) {
		return false
	}

	path := bresenham_los(from, to)
	return !slices.ContainsFunc(path, w.IsOpaque)
}

func bresenham_los(from, to types.Pos) []types.Pos {
	var path []types.Pos
	x := from.X
	y := from.Y
	dx := to.X - from.X
	sx := 1
	if dx < 0 {
		dx = -dx
		sx = -1
	}
	dy := to.Y - from.Y
	sy := 1
	if dy < 0 {
		dy = -dy
		sy = -1
	}
	p := dx - dy
	for i := 0; true; i++ {
		if x == to.X && y == to.Y {
			break
		}
		if i != 0 {
			// skip the first cell and the last cell since we
			// break before we hit this
			path = append(path, types.Pos{X: x, Y: y})
		}
		p1 := 2 * p
		if p1 > -dy {
			p -= dy
			x += sx
		}
		if p1 < dx {
			p += dx
			y += sy

		}
	}
	return path
}
