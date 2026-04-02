package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/trace"
)

func makeReactCtx(
	actors map[types.ActorID]*testutil.Actor,
	positions map[types.ActorID]types.Pos,
) Ctx {
	return Ctx{
		Sink: trace.NopSink{},
		ReactorLookup: func(id types.ActorID) (Reactor, bool) {
			a, ok := actors[id]
			return a, ok
		},
		ActorPosLookup: func(id types.ActorID) (types.Pos, bool) {
			p, ok := positions[id]
			return p, ok
		},
	}
}

func TestResolveReactIntent_ReactorNotFound(t *testing.T) {
	ctx := makeReactCtx(map[types.ActorID]*testutil.Actor{}, map[types.ActorID]types.Pos{})
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   1,
		InitiatorActorID: 2,
	})
	if err == nil {
		t.Error("expected error when reactor not found")
	}
}

func TestResolveReactIntent_InitiatorNotFound(t *testing.T) {
	reactorID := types.ActorID(1)
	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{
			reactorID: testutil.NewMockActor(reactorID),
		},
		map[types.ActorID]types.Pos{},
	)
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: 2,
	})
	if err == nil {
		t.Error("expected error when initiator not found")
	}
}

func TestResolveReactIntent_ReactorPosNotFound(t *testing.T) {
	reactorID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{
			reactorID:   testutil.NewMockActor(reactorID),
			initiatorID: testutil.NewMockActor(initiatorID),
		},
		map[types.ActorID]types.Pos{},
	)
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
	})
	if err == nil {
		t.Error("expected error when reactor position not found")
	}
}

func TestResolveReactIntent_NoHooks_ReturnsEmpty(t *testing.T) {
	reactorID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{
			reactorID:   testutil.NewMockActor(reactorID),
			initiatorID: testutil.NewMockActor(initiatorID),
		},
		map[types.ActorID]types.Pos{
			reactorID:   {X: 1, Y: 1},
			initiatorID: {X: 2, Y: 1},
		},
	)
	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 0 {
		t.Errorf("expected 0 events with no reaction hooks, got %d", len(evts))
	}
}
