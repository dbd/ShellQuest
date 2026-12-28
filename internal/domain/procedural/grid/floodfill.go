package grid

import "github.com/dbd/ShellQuest/internal/domain/types"

func FloodFill[T comparable](g *types.Grid[T], start types.Pos, visited map[types.Pos]bool) []types.Pos {
	search := []types.Pos{start}
	visited[start] = true
	value := g.Cell(start)

	for i := 0; i < len(search); i++ {
		n := search[i]
		for _, np := range n.Adjacent8() {
			if g.InBounds(np) && !visited[np] && g.Cell(np) == value {
				visited[np] = true
				search = append(search, np)
			}
		}
	}
	return search
}
