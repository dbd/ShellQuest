package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Reduce applies a domain event to the state, mutating it in place.
// Only this package may call Actor mutation methods.
func Reduce(s *State, e events.Event) []events.Event {
	switch ev := e.(type) {
	case events.DealDamage:
		return reduceDealDamage(s, ev)
	case events.HealDamage:
		return reduceHeal(s, ev)
	case events.ActorDied:
		return reduceActorDied(s, ev)
	case events.HitPointsChanged:
		return reduceHitPointsChanged(s, ev)
	case events.ApplyEffect:
		return reduceApplyEffect(s, ev)
	case events.ExpireEffect:
		return reduceExpireEffect(s, ev)
	case events.TickEffects:
		return reduceTickEffects(s, ev)
	case events.DispelEffects:
		return reduceDispelEffects(s, ev)
	case events.GrantFeature:
		return reduceGrantFeature(s, ev)
	case events.RemoveFeature:
		return reduceRemoveFeature(s, ev)
	case events.ActivateFeature:
		return reduceActivateFeature(s, ev)
	case events.TurnStarted:
		return reduceTurnStarted(s, ev)
	case events.TurnEnded:
		return reduceTurnEnded(s, ev)
	case events.TurnBudgetSpent:
		return reduceTurnBudgetSpent(s, ev)
	case events.EquipItem:
		return reduceEquipItem(s, ev)
	case events.UnequipItem:
		return reduceUnequipItem(s, ev)
	case events.DisposeItem:
		return reduceDisposeItem(s, ev)
	case events.GrantItem:
		return reduceGrantItem(s, ev)
	case events.Move:
		return reduceMove(s, ev)
	case events.Push:
		return reducePush(s, ev)
	case events.SpellSlotUsed:
		return reduceSpellSlotUsed(s, ev)
	case events.XpGained:
		return reduceXpGained(s, ev)
	case events.ClassLevelGained:
		return reduceClassLevelGained(s, ev)
	}
	return nil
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
