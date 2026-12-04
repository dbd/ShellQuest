package area

import (
	"container/heap"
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

type nodeHeap []node

func (h nodeHeap) Len() int           { return len(h) }
func (h nodeHeap) Less(i, j int) bool { return h[i].f < h[j].f }
func (h nodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)        { *h = append(*h, x.(node)) }
func (h *nodeHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func (ar *Area) Path(from, to types.Pos) ([]types.Pos, error) {
	sn := node{pos: from}

	open := &nodeHeap{sn}
	heap.Init(open)
	openBest := map[types.Pos]int{from: 0}
	closed := make(map[types.Pos]bool)

	for open.Len() > 0 {
		cn := heap.Pop(open).(node)
		if cn.g > openBest[cn.pos] {
			continue
		}
		closed[cn.pos] = true

		if cn.pos == to {
			path := []types.Pos{}
			c := cn
			for c.parent != nil {
				path = append(path, c.pos)
				c = *c.parent
			}
			slices.Reverse(path)
			return path, nil
		}

		for _, pos := range cn.pos.Adjacent8() {
			if !ar.InBounds(pos) {
				continue
			}
			if !ar.IsPassable(pos) {
				continue
			}
			if _, occupied := ar.ActorAt(pos); occupied && pos != to {
				continue
			}
			if closed[pos] {
				continue
			}
			child := node{parent: &cn, pos: pos}
			child.g = cn.g + 1
			child.h = int(ar.Distance(pos, to))
			child.f = child.g + child.h
			if best, ok := openBest[pos]; ok && child.g >= best {
				continue
			}
			openBest[pos] = child.g
			heap.Push(open, child)
		}
	}
	return []types.Pos{}, fmt.Errorf("no path")
}
