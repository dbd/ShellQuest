package world

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

type node struct {
	parent *node
	pos    types.Pos

	h int
	f int
	g int
}

func (w *World) Path(from, to types.Pos, passable bool) ([]types.Pos, error) {
	sn := node{pos: from}
	en := node{pos: to}

	open := []node{sn}
	closed := []node{}

	for len(open) > 0 {
		cn := open[0]
		index := 0

		for i, n := range open {
			if n.f < cn.f {
				cn = n
				index = i
			}
		}
		open = append(open[:index], open[index+1:]...)
		closed = append(closed, cn)

		if cn.pos == en.pos {
			path := []types.Pos{}
			c := cn
			for c.parent != nil {
				path = append(path, c.pos)
				c = *c.parent
			}
			slices.Reverse(path)
			return path, nil
		}
		children := []node{}
		for _, pos := range cn.pos.Adjacent8() {
			if !w.InBounds(pos) {
				continue
			}
			if passable && !w.IsPassable(pos) {
				continue
			}
			if _, occupied := w.ActorAt(pos); occupied && passable {
				continue
			}
			nn := node{parent: &cn, pos: pos}
			children = append(children, nn)
		}
	ChildLoop:
		for _, child := range children {
			for _, closedNode := range closed {
				if closedNode.pos == child.pos {
					continue ChildLoop
				}
			}
			child.g = cn.g + 1
			child.h = int(w.Distance(child.pos, en.pos))
			child.f = child.g + child.h

			for _, on := range open {
				if child.pos == on.pos && child.g > on.g {
					continue ChildLoop
				}
			}
			open = append(open, child)
		}
	}
	return []types.Pos{}, fmt.Errorf("no path")
}
