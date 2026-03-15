package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Reduce applies a domain event to the state, mutating it in place.
// Only this package may call Actor mutation methods.
func Reduce(s *State, e events.Event) {
	switch ev := e.(type) {
	case events.DealDamage:
		reduceDealDamage(s, ev)
	case events.ActorDied:
		reduceActorDied(s, ev)
	case events.HitPointsChanged:
		reduceHitPointsChanged(s, ev)
	case events.ApplyEffect:
		reduceApplyEffect(s, ev)
	case events.ExpireEffect:
		reduceExpireEffect(s, ev)
	case events.TickEffects:
		reduceTickEffects(s, ev)
	case events.GrantFeature:
		reduceGrantFeature(s, ev)
	case events.RemoveFeature:
		reduceRemoveFeature(s, ev)
	case events.ActivateFeature:
		reduceActivateFeature(s, ev)
	case events.TurnStarted:
		reduceTurnStarted(s, ev)
	case events.TurnEnded:
		reduceTurnEnded(s, ev)
	case events.TurnBudgetSpent:
		reduceTurnBudgetSpent(s, ev)
	case events.EquipItem:
		reduceEquipItem(s, ev)
	case events.UnequipItem:
		reduceUnequipItem(s, ev)
	case events.DisposeItem:
		reduceDisposeItem(s, ev)
	case events.GrantItem:
		reduceGrantItem(s, ev)
	case events.Move:
		reduceMove(s, ev)
	}
}

// actorFor returns the actor for the given ID, or nil if not found.
// Sub-reducers that receive nil are expected to skip their operation.
func actorFor(s *State, id types.ActorID) *Actor {
	a, ok := s.Actor(id)
	if !ok {
		return nil
	}
	return a
}
