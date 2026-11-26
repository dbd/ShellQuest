package resolve

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/trace"
)

// newTestState returns a fresh factory and state. Each test gets its own
// factory so stub feature registrations don't leak between tests.
func newTestState(t *testing.T) (*state.Factory, *state.State) {
	t.Helper()
	return newTestStateIn(t, nil)
}

// newTestStateIn is newTestState with a given world; nil uses the default.
func newTestStateIn(t *testing.T, w *world.World) (*state.Factory, *state.State) {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{World: w})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	return fac, s
}

// addActor builds an actor, adds it to s and places it at pos.
func addActor(t *testing.T, fac *state.Factory, s *state.State, b *dummies.ActorBuilder, pos types.Pos) *state.Actor {
	t.Helper()
	a, err := b.Build(fac)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if err := s.AddActor(a); err != nil {
		t.Fatalf("AddActor: %v", err)
	}
	if err := s.World.PlaceActor(a.ID(), pos); err != nil {
		t.Fatalf("PlaceActor: %v", err)
	}
	return a
}

var errHook = errors.New("hook error")

// wantHookErr fails unless err is the stub hook's own error, so a test can't
// pass on an unrelated failure.
func wantHookErr(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, errHook) {
		t.Fatalf("want the hook's error, got %v", err)
	}
}

// featureID returns the instance ID of a's only feature of type key.
func featureID(t *testing.T, a *state.Actor, key types.FeatureKey) types.FeatureInstanceID {
	t.Helper()
	var id types.FeatureInstanceID
	n := 0
	for _, f := range a.Features() {
		if f.Type() == key {
			id = f.ID()
			n++
		}
	}
	if n != 1 {
		t.Fatalf("actor %d: want exactly one %v feature, got %d", a.ID(), key, n)
	}
	return id
}

// stateCtx wires every actor lookup to s.Actors, as game.Game does. No actor
// has a controller; tests that need one override ControllerLookup.
func stateCtx(s *state.State, rng RNG) Ctx {
	return Ctx{
		RNG:   rng,
		Sink:  trace.NopSink{},
		World: s.World,
		CombatantLookup: func(id types.ActorID) (Combatant, bool) {
			a, ok := s.Actors[id]
			return a, ok
		},
		ActivatorLookup: func(id types.ActorID) (Activator, bool) {
			a, ok := s.Actors[id]
			return a, ok
		},
		HoarderLookup: func(id types.ActorID) (Hoarder, bool) {
			a, ok := s.Actors[id]
			return a, ok
		},
		ReactorLookup: func(id types.ActorID) (Reactor, bool) {
			a, ok := s.Actors[id]
			return a, ok
		},
		ControllerLookup: func(types.ActorID) (controller.Controller, bool) {
			return nil, false
		},
		TurnEnderLookup: func(id types.ActorID) (TurnEnder, bool) {
			a, ok := s.Actors[id]
			return a, ok
		},
		CasterLookup: func(id types.ActorID) (Caster, bool) {
			a, ok := s.Actors[id]
			return a, ok
		},
	}
}

// applyEvents reduces evts into s the way game does: each event's reducer
// follow-ups are applied before the next queued event. It returns every
// event applied.
func applyEvents(s *state.State, evts []events.Event) []events.Event {
	var applied []events.Event
	queue := append([]events.Event{}, evts...)
	for len(queue) > 0 {
		ev := queue[0]
		queue = queue[1:]
		applied = append(applied, ev)
		queue = append(s.Reduce(state.ReduceCtx{Sink: trace.NopSink{}}, ev), queue...)
	}
	return applied
}

// window scripts a test's reaction windows: given an applied event, it
// returns the reactions to apply, in order.
type window func(ev events.Event) []intent.Intent

// drive resolves i the way game.Apply does: it applies each event, then the
// reactions w scripts for it, then the follow-ups, each nested operation
// finishing before the next. It returns every event applied, and only i's
// own resolver error; a nested error ends only that nested operation.
func drive(s *state.State, ctx Ctx, i intent.Intent, w window) ([]events.Event, error) {
	res, err := Route(ctx, i)
	if err != nil {
		return nil, err
	}
	var applied []events.Event
	for _, ev := range res.Events {
		applied = append(applied, applyEvents(s, []events.Event{ev})...)
		if w == nil {
			continue
		}
		for _, r := range w(ev) {
			nested, _ := drive(s, ctx, r, w)
			applied = append(applied, nested...)
		}
	}
	for _, next := range res.Next {
		nested, _ := drive(s, ctx, next, w)
		applied = append(applied, nested...)
	}
	return applied, nil
}

// route drives i with no reaction windows and returns every event applied.
func route(t *testing.T, s *state.State, ctx Ctx, i intent.Intent) []events.Event {
	t.Helper()
	evts, err := drive(s, ctx, i, nil)
	if err != nil {
		t.Fatalf("Route(%T): %v", i, err)
	}
	return evts
}

// eventsOf unwraps a resolver's events, for tests that check them without
// applying.
func eventsOf(res Result, err error) ([]events.Event, error) {
	return res.Events, err
}
