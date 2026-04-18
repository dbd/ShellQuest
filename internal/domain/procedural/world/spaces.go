package world

import (
	"cmp"
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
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

func (n *Neighbor) connect(w *domain_world.World, rng rand.RNG) {
	bias := 0.81
	pos := n.StartPos
	for pos != n.EndPos {
		w.SetFloor(pos)
		f := float64(rng.Intn(100)) / 100.0
		if f < bias {
			path := pos.Path(n.EndPos)
			if len(path) == 0 {
				pos = n.EndPos
			} else {
				pos = path[0]
			}
		} else {
			pos = pos.Adjacent8()[rng.Intn(7)]
		}
	}
}

func (g *GeneratedWorld) ConnectSpaces() {
	neighbors := make(map[int][]Neighbor)
	for _, ss := range g.Spaces {
		for _, ns := range g.Spaces {
			if ss.ID == ns.ID {
				continue // Same space
			}
			var nei Neighbor
			minDistance := types.DistanceTiles(999)
			for _, sPos := range ss.Centers {
				for _, nPos := range ns.Centers {
					dist := g.World.Distance(sPos, nPos)
					if dist <= minDistance {
						nei = Neighbor{Start: ss, End: ns, StartPos: sPos, EndPos: nPos, Distance: dist}
						minDistance = dist
					}
				}
			}
			neighbors[ss.ID] = append(neighbors[ss.ID], nei)
		}
	}
	neighborKeys := slices.Sorted(maps.Keys(neighbors))
	seen := make(map[int][]int)
	connections := make(map[int]Neighbor)
	for _, k := range neighborKeys {
		var neighbor Neighbor
		dist := types.DistanceTiles(999)
		for _, n := range neighbors[k] {
			if n.Distance < dist {
				neighbor = n
				dist = n.Distance
			}

		}
		connections[k] = neighbor
		if conns, ok := seen[neighbor.End.ID]; ok {
			seen[k] = append(seen[k], neighbor.End.ID)
			if slices.Contains(conns, k) {
				continue
			}
		}
		seen[k] = append(seen[k], neighbor.End.ID)
		neighbor.connect(g.World, g.Rng)
	}
	// second pass to connect islands in a minimal fashion
	connected := []int{}
ConnectionLoop:
	for _, k := range neighborKeys {
		seen := []int{k}
		neighbor := connections[k]
		seen = append(seen, neighbor.End.ID)
		if k == 0 || neighbor.End.ID == 0 {
			connected = append(connected, seen...)
			continue // this space is 0 or directly connected
		}
		for {
			neighbor = connections[neighbor.End.ID]
			if slices.Contains(connected, neighbor.Start.ID) {
				connected = append(connected, seen...)
				continue ConnectionLoop
			}
			if slices.Contains(seen, 0) {
				break
			}
			if slices.Contains(seen, neighbor.End.ID) {
				break
			}
			seen = append(seen, neighbor.Start.ID)
		}
		if slices.Contains(seen, 0) {
			continue // this space is connected to 0 indirectly
		}
		sortedNeighbors := []Neighbor{}
		for _, sk := range seen {
			sortedNeighbors = append(sortedNeighbors, neighbors[sk]...)
		}
		slices.SortFunc(sortedNeighbors, func(a, b Neighbor) int {
			res := cmp.Compare(a.Distance, b.Distance)
			if res == 0 {
				return cmp.Compare(a.End.ID, b.End.ID)
			}
			return res
		})
		for _, n := range sortedNeighbors {
			id := n.End.ID
			if !slices.Contains(connected, id) {
				continue
			}
			connected = append(connected, seen...)
			n.connect(g.World, g.Rng)
			continue ConnectionLoop

		}
		connected = append(connected, seen...)
	}
}
