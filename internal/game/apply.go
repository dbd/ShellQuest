package game

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// ReactFunc offers an applied event to one actor's controller and returns the
// reaction it chose, pinned to that actor and event. It reports false when
// the actor doesn't react.
type ReactFunc func(sink trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool)

// Apply resolves i as one operation, under its own span in sink:
//  1. Route i with a new operation ID.
//  2. Reduce all of the result's events in order: they happen at once, so
//     every window sees all of them applied.
//  3. Offer each event, in order, to every actor in turn order, and apply
//     each chosen reaction as a nested operation before the next actor is
//     offered it.
//  4. Apply the follow-ups in order, each as a nested operation.
//
// It returns every event applied under this operation, nested work and
// reducer follow-ups included. A resolver error discards that call's result;
// Apply returns only its own resolver's error, and a nested error ends only
// that nested operation, recorded in its span.
func (g *Game) Apply(sink trace.Sink, i intent.Intent) ([]events.Event, error) {
	g.ops++
	opID := g.ops
	span, end := sink.BeginSpan(&trace.EventRaw{Name: i.Name(), Fields: map[string]any{"op": opID}})
	res, err := resolve.Route(g.resolveCtx(span, opID), i)
	if err != nil {
		span.Emit(trace.ErrorEvent("resolve failed", err))
		end(map[string]any{"op": opID, "err": err.Error()})
		return nil, err
	}
	var applied []events.Event
	for _, ev := range res.Events {
		applied = append(applied, g.reduce(span, ev)...)
	}
	for _, ev := range res.Events {
		applied = append(applied, g.window(span, ev)...)
	}
	for _, next := range res.Next {
		nested, _ := g.Apply(span, next)
		applied = append(applied, nested...)
	}
	end(map[string]any{"op": opID})
	return applied, nil
}

// window offers ev to each actor in turn order and applies the reactions
// chosen, one at a time, so a later reactor sees what an earlier one did.
func (g *Game) window(sink trace.Sink, ev events.Event) []events.Event {
	if g.react == nil {
		return nil
	}
	var applied []events.Event
	for _, actorID := range g.order() {
		r, ok := g.react(sink, actorID, ev)
		if !ok {
			continue
		}
		nested, _ := g.Apply(sink, r)
		applied = append(applied, nested...)
	}
	return applied
}

// reduce applies ev and drains its reducer follow-ups depth-first, returning
// every event applied. Follow-ups open no windows.
func (g *Game) reduce(sink trace.Sink, ev events.Event) []events.Event {
	var applied []events.Event
	queue := []events.Event{ev}
	for len(queue) > 0 {
		e := queue[0]
		queue = queue[1:]
		if died, ok := e.(events.ActorDied); ok {
			if a, exists := g.state.Actors[died.ActorID]; exists {
				sink.Emit(NewActorDiedEvent(died.ActorID, a.Name()))
			}
		}
		applied = append(applied, e)
		queue = append(g.state.Reduce(state.ReduceCtx{Sink: sink}, e), queue...)
	}
	return applied
}

// order returns the turn order of the current mode.
func (g *Game) order() []types.ActorID {
	switch g.mode {
	case CombatMode:
		if g.combat != nil {
			return g.combat.order
		}
	case ExplorationMode:
		if g.exploration != nil {
			return g.exploration.order
		}
	}
	return nil
}
