package hooks_test

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// fakeLookup is a hooks.ReactionLookup over fixed actors and positions.
type fakeLookup struct {
	actors map[types.ActorID]hooks.ReactionActor
	pos    map[types.ActorID]types.Pos
}

func (l fakeLookup) Actor(id types.ActorID) (hooks.ReactionActor, bool) {
	a, ok := l.actors[id]
	return a, ok
}

func (l fakeLookup) PosOf(id types.ActorID) (types.Pos, bool) {
	p, ok := l.pos[id]
	return p, ok
}

func reactionLookup() fakeLookup {
	return fakeLookup{
		actors: map[types.ActorID]hooks.ReactionActor{1: testutil.NewMockActor(1), 2: testutil.NewMockActor(2)},
		pos:    map[types.ActorID]types.Pos{1: {X: 1, Y: 1}, 2: {X: 3, Y: 1}},
	}
}

func TestNewReactionCtx_MapsEvents(t *testing.T) {
	cases := []struct {
		name     string
		ev       events.Event
		wantFrom types.Pos
	}{
		{"move", events.Move{TargetActorID: 2, FromPos: types.Pos{X: 2, Y: 1}, TargetPos: types.Pos{X: 3, Y: 1}}, types.Pos{X: 2, Y: 1}},
		{"attack", events.Attack{AttackerID: 2, DefenderID: 1}, types.Pos{}},
		{"damage", events.DealDamage{AttackerID: 2, DefenderID: 1, Amount: 3}, types.Pos{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rctx, ok := hooks.NewReactionCtx(tc.ev, 1, reactionLookup())
			if !ok {
				t.Fatal("want a context, got none")
			}
			if !reflect.DeepEqual(rctx.Event, tc.ev) {
				t.Errorf("Event: want %v, got %v", tc.ev, rctx.Event)
			}
			if rctx.ReactorActorID != 1 || rctx.Reactor == nil || rctx.Reactor.ID() != 1 ||
				rctx.InitiatorActorID != 2 || rctx.Initiator == nil || rctx.Initiator.ID() != 2 {
				t.Errorf("actors: want reactor 1 and initiator 2, got %+v", rctx)
			}
			if rctx.ReactorPos != (types.Pos{X: 1, Y: 1}) || rctx.InitiatorPos != (types.Pos{X: 3, Y: 1}) {
				t.Errorf("positions: got reactor %v initiator %v", rctx.ReactorPos, rctx.InitiatorPos)
			}
			if rctx.InitiatorFromPos != tc.wantFrom {
				t.Errorf("InitiatorFromPos: want %v, got %v", tc.wantFrom, rctx.InitiatorFromPos)
			}
		})
	}
}

func TestNewReactionCtx_NoWindow(t *testing.T) {
	move := events.Move{TargetActorID: 2, FromPos: types.Pos{X: 2, Y: 1}}
	noInitiator := reactionLookup()
	delete(noInitiator.actors, 2)
	noReactorPos := reactionLookup()
	delete(noReactorPos.pos, 1)
	noInitiatorPos := reactionLookup()
	delete(noInitiatorPos.pos, 2)

	cases := []struct {
		name    string
		ev      events.Event
		reactor types.ActorID
		lookup  fakeLookup
	}{
		{"unmapped event", events.TurnEnded{}, 1, reactionLookup()},
		{"reactor is the initiator", move, 2, reactionLookup()},
		{"initiator missing", move, 1, noInitiator},
		{"reactor position missing", move, 1, noReactorPos},
		{"initiator position missing", move, 1, noInitiatorPos},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if rctx, ok := hooks.NewReactionCtx(tc.ev, tc.reactor, tc.lookup); ok {
				t.Errorf("want no context, got %+v", rctx)
			}
		})
	}
}
