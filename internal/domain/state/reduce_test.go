package state

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

// observerFeature records every event it observes and returns whatever emit
// produces for it.
type observerFeature struct {
	id     types.FeatureInstanceID
	seen   []events.Event
	owners []types.ActorID
	emit   func(ctx *hooks.EventCtx) []events.Event
}

func (f *observerFeature) ID() types.FeatureInstanceID { return f.id }
func (f *observerFeature) Type() types.FeatureKey      { return "test.observer" }
func (f *observerFeature) Name() string                { return "TestObserver" }
func (f *observerFeature) ToParams() types.Params      { return nil }

func (f *observerFeature) OnEvent(ctx *hooks.EventCtx) []events.Event {
	f.seen = append(f.seen, ctx.Event)
	f.owners = append(f.owners, ctx.Owner.ID())
	if f.emit == nil {
		return nil
	}
	return f.emit(ctx)
}

// newObservedState builds a State holding one actor per ID, each with its own
// observer, added in the given order.
func newObservedState(t *testing.T, ids ...types.ActorID) (*State, map[types.ActorID]*observerFeature) {
	t.Helper()
	f := &Factory{}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	obs := make(map[types.ActorID]*observerFeature, len(ids))
	for _, id := range ids {
		a, err := f.NewActor(map[string]any{"id": uint64(id), "hp": 10, "maxHp": 10})
		if err != nil {
			t.Fatalf("NewActor: %v", err)
		}
		o := &observerFeature{id: types.NewFeatureInstanceID()}
		a.addFeature(o)
		s.Actors[id] = a
		obs[id] = o
	}
	return s, obs
}

func TestReduce_OnEventSeesEachEvent(t *testing.T) {
	s, obs := newObservedState(t, 1)
	evts := []events.Event{
		events.TurnStarted{ActorID: 1, TurnNumber: 1},
		events.TurnBudgetSpent{ActorID: 1, Cost: types.CostBonusAction},
		events.TurnEnded{ActorID: 1},
	}
	for _, e := range evts {
		s.Reduce(reduceCtx(s), e)
	}

	o := obs[1]
	if !reflect.DeepEqual(o.seen, evts) {
		t.Errorf("seen = %v, want %v", o.seen, evts)
	}
	for i, owner := range o.owners {
		if owner != 1 {
			t.Errorf("owners[%d] = %d, want 1", i, owner)
		}
	}
	if !s.Actors[1].TurnBudget().BonusActionUsed {
		t.Error("reducer did not run before observers: bonus action not spent")
	}
}

func TestReduce_OnEventFollowUpsReturned(t *testing.T) {
	s, obs := newObservedState(t, 1)
	followUp := events.ExpireEffect{TargetID: 1, Reason: "observed"}
	obs[1].emit = func(ctx *hooks.EventCtx) []events.Event {
		if _, ok := ctx.Event.(events.TurnEnded); !ok {
			return nil
		}
		return []events.Event{followUp}
	}

	got := s.Reduce(reduceCtx(s), events.TurnEnded{ActorID: 1})
	want := []events.Event{followUp}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Reduce = %v, want %v", got, want)
	}
}

func TestReduce_OnEventSeesOtherActorsEvents(t *testing.T) {
	s, obs := newObservedState(t, 1, 2)
	e := events.TurnStarted{ActorID: 1, TurnNumber: 1}
	s.Reduce(reduceCtx(s), e)

	o := obs[2]
	if len(o.seen) != 1 || o.seen[0] != e {
		t.Fatalf("actor 2 observer seen = %v, want [%v]", o.seen, e)
	}
	if o.owners[0] != 2 {
		t.Errorf("owner = %d, want 2", o.owners[0])
	}
}

// TestReduce_OnEventOrder checks that the reducer's own follow-ups come first,
// then each observer's in ascending actor-ID order. State.Actors is a map, so
// the reduce runs repeatedly to expose any dependence on iteration order.
func TestReduce_OnEventOrder(t *testing.T) {
	s, obs := newObservedState(t, 3, 1, 2)
	for id, o := range obs {
		o.emit = func(ctx *hooks.EventCtx) []events.Event {
			if _, ok := ctx.Event.(events.ExpireEffect); !ok {
				return nil
			}
			return []events.Event{events.TurnEnded{ActorID: id}}
		}
	}

	castID := types.NewCastInstanceID()
	e := events.ExpireEffect{TargetID: 1, EffectType: types.EffectConcentrating, CastInstanceID: castID}
	want := []events.Event{
		events.DispelEffects{CastInstanceID: castID},
		events.TurnEnded{ActorID: 1},
		events.TurnEnded{ActorID: 2},
		events.TurnEnded{ActorID: 3},
	}
	for range 50 {
		got := s.Reduce(reduceCtx(s), e)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Reduce = %v, want %v", got, want)
		}
	}
}
