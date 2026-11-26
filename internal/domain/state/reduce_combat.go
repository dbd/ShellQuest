package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func reduceDealDamage(ctx ReduceCtx, s *State, ev events.DealDamage) []events.Event {
	a := actorFor(s, ev.DefenderID)
	if a == nil {
		return nil
	}
	wasDead := a.IsDead()
	a.applyDamage(ev.Amount)
	ctx.Sink.Emit(&trace.EventRaw{
		Name: fmt.Sprintf("%s took %d damage", a.Name(), ev.Amount),
	})
	if a.IsDead() && !wasDead {
		return []events.Event{events.ActorDied{ActorID: ev.DefenderID}}
	}
	return nil
}

func reduceHeal(ctx ReduceCtx, s *State, ev events.HealDamage) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return nil
	}
	a.applyHeal(ev.Amount)
	ctx.Sink.Emit(&trace.EventRaw{
		Name: fmt.Sprintf("%s healed %d damage", a.Name(), ev.Amount),
	})
	return nil
}

// reduceActorDied awards XP to all living actors hostile to the dead actor.
func reduceActorDied(s *State, ev events.ActorDied) []events.Event {
	dead, ok := s.Actor(ev.ActorID)
	if !ok {
		return nil
	}
	xp := rules.XPForCR(dead.CR())
	if xp == 0 {
		return nil
	}
	var recipients []types.ActorID
	for _, a := range s.Actors {
		if a.ID() == ev.ActorID || a.IsDead() {
			continue
		}
		if rules.IsHostile(dead, a) {
			recipients = append(recipients, a.ID())
		}
	}
	if len(recipients) == 0 {
		return nil
	}
	share := xp / len(recipients)
	if share == 0 {
		return nil
	}
	evts := make([]events.Event, len(recipients))
	for i, id := range recipients {
		evts[i] = events.XpGained{ActorID: id, Amount: share}
	}
	return evts
}

// reduceHitPointsChanged is informational; hp is authoritative via DealDamage/heal events.
func reduceHitPointsChanged(s *State, ev events.HitPointsChanged) []events.Event { return nil }
