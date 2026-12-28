package grid

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func EdgeDistances[T comparable](g *types.Grid[T], tiles []types.Pos) (map[types.Pos]int, []types.Pos) {
	distances := make(map[types.Pos]int)
	centers := []types.Pos{}
	if len(tiles) == 0 {
		return distances, centers
	}
	value := g.Cell(tiles[0])
	q := []types.Pos{}
	for _, t := range tiles {
		neighbors := t.Adjacent8()
		if slices.ContainsFunc(neighbors, func(p types.Pos) bool {
			return value != g.Cell(p) || !g.InBounds(p)
		}) {
			q = append(q, t)
			distances[t] = 1
			continue
		} else {
			distances[t] = 0
		}
	}
	for i := 0; i < len(q); i++ {
		t := q[i]
		neighbors := t.Adjacent8()
		for _, n := range neighbors {
			if d, ok := distances[n]; ok && d == 0 {
				distances[n] = distances[t] + 1
				q = append(q, n)
			}
		}
	}
	slices.Reverse(q)
	for _, p := range q {
		if distances[p] != distances[q[0]] {
			break
		}
		centers = append(centers, p)
	}

	return distances, centers
}
