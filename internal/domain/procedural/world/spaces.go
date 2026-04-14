package world

import (
	"fmt"
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
)

type Space struct {
	ID            int
	Centers       []types.Pos
	WallDistances map[types.Pos]int
	Tiles         []types.Pos
}

type Neighbor struct {
	Start    Space
	End      Space
	StartPos types.Pos
	EndPos   types.Pos
	Distance types.DistanceTiles
}

func (g *WorldGenerator) identifySpaces(w *domain_world.World) {
	visited := make(map[types.Pos]bool)

	var spaces []Space

	id := 0

	for y := 0; y < g.Spec.Height; y++ {
		for x := 0; x < g.Spec.Width; x++ {
			pos := types.Pos{X: x, Y: y}
			if !w.IsPassable(pos) || visited[pos] {
				continue
			}
			s := Space{ID: id}
			s.floodFill(w, pos, visited)
			s.wallDistances(w)
			for _, tile := range s.Tiles {
				visited[tile] = true
			}
			spaces = append(spaces, s)
			id++
		}
	}
	g.Spaces = spaces
}

func (s *Space) floodFill(w *domain_world.World, start types.Pos, visited map[types.Pos]bool) {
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

func (s *Space) wallDistances(w *domain_world.World) {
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

func (g *GeneratedWorld) ConnectSpaces() {
	distances := make(map[[2]int]Neighbor)
	nkeys := [][2]int{}
	for _, ss := range g.Spaces {
		for _, ns := range g.Spaces {
			if ss.ID == ns.ID {
				continue // Same space
			}
			k := [2]int{ss.ID, ns.ID}
			if ss.ID > ns.ID {
				k = [2]int{ns.ID, ss.ID}
			}
			if _, ok := distances[k]; ok {
				continue // already calculated the inverse
			}
			nkeys = append(nkeys, k)
			fmt.Printf("Checking %d - %d\n", ss.ID, ns.ID)
			minDistance := types.DistanceTiles(999)
			for _, sPos := range ss.Centers {
				for _, nPos := range ns.Centers {
					dist := g.World.Distance(sPos, nPos)
					if dist < minDistance {
						distances[k] = Neighbor{Start: ss, End: ns, StartPos: sPos, EndPos: nPos, Distance: dist}
						minDistance = dist
					}
				}
			}
		}
	}
	bias := 0.40
	seen := []int{}
	for _, neighbor := range distances {
		if slices.Contains(seen, neighbor.End.ID) || slices.Contains(seen, neighbor.Start.ID) {
			continue
		}
		seen = append(seen, neighbor.End.ID)
		seen = append(seen, neighbor.Start.ID)
		pos := neighbor.StartPos
		for pos != neighbor.EndPos {
			g.World.SetFloor(pos)
			if float64(g.Rng.Intn(100)/100) < bias {
				path := pos.Path(neighbor.EndPos)
				if len(path) == 0 {
					pos = neighbor.EndPos
				} else {
					pos = path[0]
				}
			} else {
				pos = pos.Adjacent8()[g.Rng.Intn(7)]
			}
		}
	}
}

func intArrayToSlice(a [2]int) []int {
	r := []int{}
	for _, i := range a {
		r = append(r, i)
	}
	return r
}
