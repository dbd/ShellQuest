package area

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// View interface implementation

func (ar *Area) InBounds(p types.Pos) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < ar.Width && p.Y < ar.Height
}

func (ar *Area) IsPassable(p types.Pos) bool {
	if !ar.InBounds(p) {
		return false
	}
	return !ar.Tiles[p].Blocked
}

func (ar *Area) IsOpaque(p types.Pos) bool {
	if !ar.InBounds(p) {
		return true // Out of bounds blocks sight
	}
	return ar.Tiles[p].Opaque
}

func (ar *Area) PosOf(id types.ActorID) (types.Pos, bool) {
	p, ok := ar.ActorPos[id]
	return p, ok
}

func (ar *Area) ActorAt(p types.Pos) (types.ActorID, bool) {
	id, ok := ar.Occupant[p]
	return id, ok
}

func (ar *Area) ActorsInWorld() []types.ActorID {
	actors := make([]types.ActorID, 0, len(ar.ActorPos))
	for id := range ar.ActorPos {
		actors = append(actors, id)
	}
	return actors
}

func (ar *Area) ClosestActors(target types.ActorID) ([]types.ActorID, error) {
	actors := []types.ActorID{}
	actorPos := []types.ActorPos{}
	tPos, ok := ar.PosOf(target)
	if !ok {
		return actors, fmt.Errorf("target does not exist in the world")
	}
	for _, a := range ar.ActorsInWorld() {
		if a == target {
			continue
		}
		p, ok := ar.PosOf(a)
		if !ok {
			continue
		}
		actorPos = append(actorPos, types.ActorPos{ActorID: a, Pos: p})
	}
	slices.SortFunc(actorPos, func(a, b types.ActorPos) int {
		if d := cmp.Compare(ar.Distance(tPos, a.Pos), ar.Distance(tPos, b.Pos)); d != 0 {
			return d
		}
		return cmp.Compare(a.ActorID, b.ActorID)
	})
	for _, ap := range actorPos {
		actors = append(actors, ap.ActorID)
	}
	return actors, nil

}

func (ar *Area) TilesInAoE(origin, target types.Pos, aoe types.AoESpec) ([]types.Pos, error) {
	tiles := []types.Pos{}
	center := target
	if aoe.CasterOrigin {
		center = origin
	}
	switch aoe.Shape {
	case types.AoENone:
		return tiles, fmt.Errorf("invalid aoespec")
	case types.AoESphere:
		return ar.InRange(center, aoe.Radius), nil
	case types.AoECube:
		l := int(aoe.Length)
		// target is the bottom left corner
		// y=0 is the top row so decrement to go "up"
		if aoe.CasterOrigin {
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
	case types.AoECone:
		dx := target.X - origin.X
		dy := target.Y - origin.Y
		for _, pos := range ar.InRange(origin, aoe.Length) {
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
	return tiles, fmt.Errorf("invalid aoespec")

}
func (ar *Area) ActorsInAoE(origin, target types.Pos, aoe types.AoESpec) ([]types.ActorID, error) {
	actors := []types.ActorID{}
	tiles, err := ar.TilesInAoE(origin, target, aoe)
	if err != nil {
		return actors, err
	}
	for _, pos := range tiles {
		if id, ok := ar.ActorAt(pos); ok {
			actors = append(actors, id)
		}
	}
	return actors, nil
}
