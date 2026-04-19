package world

import (
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (s *Space) FloodFill(w *World, start types.Pos, visited map[types.Pos]bool) {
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
	s.Tiles = tiles
}

func (s *Space) ComputeWallDistances(w *World) {
	wallDist := make(map[types.Pos]int)
	centers := make(map[int][]types.Pos)
	for len(wallDist) < len(s.Tiles) {
		td := make(map[types.Pos]int)
		for _, pos := range s.Tiles {
			if _, ok := wallDist[pos]; ok {
				continue
			}
			neighbors := pos.Adjacent8()
			if slices.ContainsFunc(neighbors, func(p types.Pos) bool {
				return !w.IsPassable(p)
			}) {
				wallDist[pos] = 1
				centers[1] = append(centers[1], pos)
				continue
			}
			distances := []int{}
			for _, np := range neighbors {
				if op, ok := wallDist[np]; ok {
					distances = append(distances, op+1)
				}
			}
			if len(distances) > 0 {
				d := slices.Min(distances)
				td[pos] = d
				centers[d] = append(centers[d], pos)
			}
		}
		maps.Copy(wallDist, td)
	}
	s.WallDistances = wallDist
	maxDist := 0
	for k := range centers {
		if k > maxDist {
			maxDist = k
		}
	}
	s.Centers = centers[maxDist]
}
