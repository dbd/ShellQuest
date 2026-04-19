package world

import (
	"cmp"
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

type Neighbor struct {
	Start    domain_world.Space
	End      domain_world.Space
	StartPos types.Pos
	EndPos   types.Pos
	Distance types.DistanceTiles
}

func (g *WorldGenerator) identifySpaces(w *domain_world.World) {
	visited := make(map[types.Pos]bool)

	var spaces []domain_world.Space

	id := 0

	for y := 0; y < g.Spec.Height; y++ {
		for x := 0; x < g.Spec.Width; x++ {
			pos := types.Pos{X: x, Y: y}
			if !w.IsPassable(pos) || visited[pos] {
				continue
			}
			s := domain_world.Space{ID: id}
			s.FloodFill(w, pos, visited)
			s.ComputeWallDistances(w)
			for _, tile := range s.Tiles {
				visited[tile] = true
			}
			spaces = append(spaces, s)
			id++
		}
	}
	g.Spaces = spaces
	w.Spaces = spaces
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
