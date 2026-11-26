package state

import (
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// ReduceCtx is what a reduction runs with. Sink is the span of the operation
// applying the event. A ReduceCtx is built for one Reduce call and never
// stored, so a per-call context.Context can join it later.
type ReduceCtx struct {
	Sink trace.Sink
}

// Reduce applies a domain event to the state, mutating it in place, then runs
// every OnEvent observer. It returns the reducer's follow-up events followed by
// the observers'. Only this package may call Actor mutation methods.
func (s *State) Reduce(ctx ReduceCtx, e events.Event) []events.Event {
	out := reduceEvent(ctx, s, e)
	return append(out, observe(s, e)...)
}

// observe runs every actor's OnEvent hooks for e, visiting actors in ascending
// ID order and each actor's features in feature-list order.
func observe(s *State, e events.Event) []events.Event {
	var out []events.Event
	for _, id := range slices.Sorted(maps.Keys(s.Actors)) {
		a := s.Actors[id]
		for _, h := range hooks.Of[hooks.OnEvent](a.Hooks()) {
			out = append(out, h.OnEvent(&hooks.EventCtx{Event: e, Owner: a})...)
		}
	}
	return out
}

func reduceEvent(ctx ReduceCtx, s *State, e events.Event) []events.Event {
	switch ev := e.(type) {
	case events.DealDamage:
		return reduceDealDamage(ctx, s, ev)
	case events.HealDamage:
		return reduceHeal(ctx, s, ev)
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
		return reduceTurnStarted(ctx, s, ev)
	case events.TurnEnded:
		return reduceTurnEnded(ctx, ev)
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
		return reduceMove(ctx, s, ev)
	case events.Push:
		return reducePush(ctx, s, ev)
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
