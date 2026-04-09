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

func (w *World) ActorsInArea() []types.ActorID {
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
	for _, a := range w.ActorsInArea() {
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
