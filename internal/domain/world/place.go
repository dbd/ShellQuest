package world

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// PlaceActor places an actor at a position
// Returns error if position is invalid, blocked, or occupied
func (w *World) PlaceActor(id types.ActorID, p types.Pos) error {
	if !w.InBounds(p) {
		return fmt.Errorf("position %v out of bounds", p)
	}

	if !w.IsPassable(p) {
		return fmt.Errorf("position %v is blocked", p)
	}

	if occupant, occupied := w.Occupant[p]; occupied {
		return fmt.Errorf("position %v already occupied by actor %d", p, occupant)
	}

	// Remove from old position if actor was already placed
	if oldPos, exists := w.ActorPos[id]; exists {
		delete(w.Occupant, oldPos)
	}

	// Place at new position
	w.ActorPos[id] = p
	w.Occupant[p] = id

	return nil
}

// MoveActor moves an actor from their current position to a new position
// Returns error if actor not in world, or destination invalid/blocked/occupied
func (w *World) MoveActor(id types.ActorID, to types.Pos) error {
	// Check actor exists in world
	from, exists := w.ActorPos[id]
	if !exists {
		return fmt.Errorf("actor %d not in world", id)
	}

	if !w.InBounds(to) {
		return fmt.Errorf("position %v out of bounds", to)
	}

	if !w.IsPassable(to) {
		return fmt.Errorf("position %v is blocked", to)
	}

	if occupant, occupied := w.Occupant[to]; occupied && occupant != id {
		return fmt.Errorf("position %v already occupied by actor %d", to, occupant)
	}

	// Move actor
	delete(w.Occupant, from)
	w.ActorPos[id] = to
	w.Occupant[to] = id

	return nil
}

// RemoveActor removes an actor from the world
// Returns error if actor not in world
func (w *World) RemoveActor(id types.ActorID) error {
	pos, exists := w.ActorPos[id]
	if !exists {
		return fmt.Errorf("actor %d not in world", id)
	}

	delete(w.ActorPos, id)
	delete(w.Occupant, pos)

	return nil
}

// Swap exchanges the positions of two actors
// Both actors must be in the world
func (w *World) Swap(a, b types.ActorID) error {
	posA, existsA := w.ActorPos[a]
	posB, existsB := w.ActorPos[b]

	if !existsA {
		return fmt.Errorf("actor %d not in world", a)
	}
	if !existsB {
		return fmt.Errorf("actor %d not in world", b)
	}

	// Swap positions
	w.ActorPos[a] = posB
	w.ActorPos[b] = posA
	w.Occupant[posA] = b
	w.Occupant[posB] = a

	return nil
}
