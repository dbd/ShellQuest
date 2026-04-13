package world

import (
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
)

type Space struct {
	ID     int
	Center types.Pos
	Tiles  []types.Pos
}

func (g *WorldGenerator) identifySpaces(w *domain_world.World) []Space {
	visited := make(map[types.Pos]bool)

	var spaces []Space

	id := 0

	for y := 0; y < g.Spec.Height; y++ {
		for x := 0; x < g.Spec.Width; x++ {
			pos := types.Pos{X: x, Y: y}
			if !w.IsPassable(pos) || visited[pos] {
				continue
			}
			tiles := g.floodFill(w, pos, visited)
			for _, tile := range tiles {
				visited[tile] = true
			}
			spaces = append(spaces, Space{ID: id, Center: pos, Tiles: tiles})
		}
	}
	return spaces
}

func (g *WorldGenerator) floodFill(w *domain_world.World, start types.Pos, visited map[types.Pos]bool) []types.Pos {
	tiles := []types.Pos{}
	search := []types.Pos{start}
	visited[start] = true

	for len(search) > 0 {
		cp := search[0]
		search = search[1:]
		tiles = append(tiles, cp)
		for _, np := range cp.Adjacent8() {
			if !visited[np] && w.IsPassable(np) {
				visited[np] = true
				search = append(search, np)
			}
		}
	}
	return tiles
}

func (g *WorldGenerator) center(w *domain_world.World, ps []types.Pos) map[types.Pos]int {
	wallDist := make(map[types.Pos]int)
	for len(wallDist) < len(ps) {
		td := make(map[types.Pos]int)
		for _, pos := range ps {
			if _, ok := wallDist[pos]; ok {
				continue
			}
			neighbors := pos.Adjacent8()
			if slices.ContainsFunc(neighbors, func(p types.Pos) bool {
				return !w.IsPassable(p)
			}) {
				wallDist[pos] = 1
				continue
			}
			distances := []int{}
			for _, np := range neighbors {
				if op, ok := wallDist[np]; ok {
					distances = append(distances, op+1)
				}
			}
			if len(distances) > 0 {
				td[pos] = slices.Min(distances)
			}
		}
		maps.Copy(wallDist, td)
	}
	return wallDist
}
