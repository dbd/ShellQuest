package state

import "github.com/dbd/ShellQuest/internal/domain/events"

func reduceDealDamage(s *State, ev events.DealDamage) []events.Event {
	a := actorFor(s, ev.DefenderID)
	if a == nil {
		return nil
	}
	a.applyDamage(ev.Amount)
	return nil
}

// reduceActorDied is a no-op: IsDead() derives from hp <= 0, nothing to store.
func reduceActorDied(s *State, ev events.ActorDied) []events.Event { return nil }

// reduceHitPointsChanged is informational; hp is authoritative via DealDamage/heal events.
func reduceHitPointsChanged(s *State, ev events.HitPointsChanged) []events.Event { return nil }
