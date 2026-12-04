package area

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// PlaceActor places an actor at a position
// Returns error if position is invalid, blocked, or occupied
func (ar *Area) PlaceActor(id types.ActorID, p types.Pos) error {
	if !ar.InBounds(p) {
		return fmt.Errorf("position %v out of bounds", p)
	}

	if !ar.IsPassable(p) {
		return fmt.Errorf("position %v is blocked", p)
	}

	if occupant, occupied := ar.Occupant[p]; occupied {
		return fmt.Errorf("position %v already occupied by actor %d", p, occupant)
	}

	// Remove from old position if actor was already placed
	if oldPos, exists := ar.ActorPos[id]; exists {
		delete(ar.Occupant, oldPos)
	}

	// Place at new position
	ar.ActorPos[id] = p
	ar.Occupant[p] = id

	return nil
}

// MoveActor moves an actor from their current position to a new position
// Returns error if actor not in world, or destination invalid/blocked/occupied
func (ar *Area) MoveActor(id types.ActorID, to types.Pos) error {
	// Check actor exists in world
	from, exists := ar.ActorPos[id]
	if !exists {
		return fmt.Errorf("actor %d not in world", id)
	}

	if !ar.InBounds(to) {
		return fmt.Errorf("position %v out of bounds", to)
	}

	if !ar.IsPassable(to) {
		return fmt.Errorf("position %v is blocked", to)
	}

	if occupant, occupied := ar.Occupant[to]; occupied && occupant != id {
		return fmt.Errorf("position %v already occupied by actor %d", to, occupant)
	}

	// Move actor
	delete(ar.Occupant, from)
	ar.ActorPos[id] = to
	ar.Occupant[to] = id

	return nil
}

// RemoveActor removes an actor from the world
// Returns error if actor not in world
func (ar *Area) RemoveActor(id types.ActorID) error {
	pos, exists := ar.ActorPos[id]
	if !exists {
		return fmt.Errorf("actor %d not in world", id)
	}

	delete(ar.ActorPos, id)
	delete(ar.Occupant, pos)

	return nil
}

// Swap exchanges the positions of two actors
// Both actors must be in the world
func (ar *Area) Swap(a, b types.ActorID) error {
	posA, existsA := ar.ActorPos[a]
	posB, existsB := ar.ActorPos[b]

	if !existsA {
		return fmt.Errorf("actor %d not in world", a)
	}
	if !existsB {
		return fmt.Errorf("actor %d not in world", b)
	}

	// Swap positions
	ar.ActorPos[a] = posB
	ar.ActorPos[b] = posA
	ar.Occupant[posA] = b
	ar.Occupant[posB] = a

	return nil
}
