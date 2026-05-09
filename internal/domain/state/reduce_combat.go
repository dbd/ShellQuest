package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/trace"
)

func reduceDealDamage(s *State, ev events.DealDamage) []events.Event {
	a := actorFor(s, ev.DefenderID)
	if a == nil {
		return nil
	}
	a.applyDamage(ev.Amount)
	s.Sink.Emit(&trace.EventRaw{
		Name: fmt.Sprintf("%s took %d damage", a.Name(), ev.Amount),
	})
	return nil
}

func reduceHeal(s *State, ev events.HealDamage) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return nil
	}
	a.applyHeal(ev.Amount)
	s.Sink.Emit(&trace.EventRaw{
		Name: fmt.Sprintf("%s healed %d damage", a.Name(), ev.Amount),
	})
	return nil
}

// reduceActorDied is a no-op: IsDead() derives from hp <= 0, nothing to store.
func reduceActorDied(s *State, ev events.ActorDied) []events.Event { return nil }

// reduceHitPointsChanged is informational; hp is authoritative via DealDamage/heal events.
func reduceHitPointsChanged(s *State, ev events.HitPointsChanged) []events.Event { return nil }
