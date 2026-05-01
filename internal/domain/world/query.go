package world

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// View interface implementation

func (w *World) InBounds(p types.Pos) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < w.Width && p.Y < w.Height
}

func (w *World) IsPassable(p types.Pos) bool {
	if !w.InBounds(p) {
		return false
	}
	_, ok := w.Blocked[p]
	return !ok
}

func (w *World) IsOpaque(p types.Pos) bool {
	if !w.InBounds(p) {
		return true // Out of bounds blocks sight
	}
	_, ok := w.Opaque[p]
	return ok
}

func (w *World) PosOf(id types.ActorID) (types.Pos, bool) {
	p, ok := w.ActorPos[id]
	return p, ok
}

func (w *World) ActorAt(p types.Pos) (types.ActorID, bool) {
	id, ok := w.Occupant[p]
	return id, ok
}

func (w *World) ActorsInWorld() []types.ActorID {
	actors := make([]types.ActorID, 0, len(w.ActorPos))
	for id := range w.ActorPos {
		actors = append(actors, id)
	}
	return actors
}

func (w *World) ClosestActors(target types.ActorID) ([]types.ActorID, error) {
	actors := []types.ActorID{}
	actorPos := []types.ActorPos{}
	tPos, ok := w.PosOf(target)
	if !ok {
		return actors, fmt.Errorf("target does not exist in the world")
	}
	for _, a := range w.ActorsInWorld() {
		if a == target {
			continue
		}
		p, ok := w.PosOf(a)
		if !ok {
			continue
		}
		actorPos = append(actorPos, types.ActorPos{ActorID: a, Pos: p})
	}
	slices.SortFunc(actorPos, func(a, b types.ActorPos) int {
		if d := cmp.Compare(w.Distance(tPos, a.Pos), w.Distance(tPos, b.Pos)); d != 0 {
			return d
		}
		return cmp.Compare(a.ActorID, b.ActorID)
	})
	for _, ap := range actorPos {
		actors = append(actors, ap.ActorID)
	}
	return actors, nil

}

func (w *World) TilesInArea(origin, target types.Pos, area types.AreaSpec) ([]types.Pos, error) {
	tiles := []types.Pos{}
	center := target
	if area.CasterOrigin {
		center = origin
	}
	switch area.Shape {
	case types.AreaNone:
		return tiles, fmt.Errorf("invalid areaspec")
	case types.AreaSphere:
		return w.InRange(center, area.Radius), nil
	case types.AreaCube:
		l := int(area.Length)
		// target is the bottom left corner
		// y=0 is the top row so decrement to go "up"
		if area.CasterOrigin {
			l := l / 2
			for y := center.Y - l; y <= center.Y+l; y++ {
				for x := center.X - l; x <= center.X+l; x++ {
					tiles = append(tiles, types.Pos{X: x, Y: y})
				}
			}

		} else {
			for y := center.Y; y > center.Y-l; y-- {
				for x := center.X; x < center.X+l; x++ {
					tiles = append(tiles, types.Pos{X: x, Y: y})
				}
			}

		}
		return tiles, nil
	case types.AreaCone:
		dx := target.X - origin.X
		dy := target.Y - origin.Y
		for _, pos := range w.InRange(origin, area.Length) {
			px := pos.X - origin.X
			py := pos.Y - origin.Y
			dot := px*dx + py*dy
			if dot <= 0 {
				continue
			}
			cross := px*dy - py*dx
			if cross < 0 {
				cross = -cross
			}
			if 2*cross <= dot {
				tiles = append(tiles, pos)
			}
		}
		return tiles, nil
	}
	return tiles, fmt.Errorf("invalid areaspec")

}
func (w *World) ActorsInArea(origin, target types.Pos, area types.AreaSpec) ([]types.ActorID, error) {
	actors := []types.ActorID{}
	tiles, err := w.TilesInArea(origin, target, area)
	if err != nil {
		return actors, err
	}
	for _, pos := range tiles {
		if id, ok := w.ActorAt(pos); ok {
			actors = append(actors, id)
		}
	}
	return actors, nil
}
