package resolve

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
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

func bothInWorld(reactorID, initiatorID types.ActorID) map[types.ActorID]types.Pos {
	return map[types.ActorID]types.Pos{
		reactorID:   {X: 1, Y: 1},
		initiatorID: {X: 2, Y: 1},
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

func TestResolveReactIntent_InitiatorPosNotFound(t *testing.T) {
	reactorID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{
			reactorID:   testutil.NewMockActor(reactorID),
			initiatorID: testutil.NewMockActor(initiatorID),
		},
		map[types.ActorID]types.Pos{
			reactorID: {X: 1, Y: 1},
			// initiatorID intentionally absent
		},
	)
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
	})
	if err == nil {
		t.Error("expected error when initiator position not found")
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
		bothInWorld(reactorID, initiatorID),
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

// stubReaction is a local test-only implementation of hooks.Reaction.
type stubReaction struct {
	id     types.FeatureInstanceID
	spec   hooks.ReactionSpec
	result hooks.ReactionResult
	err    error
}

func (s *stubReaction) ID() types.FeatureInstanceID                           { return s.id }
func (s *stubReaction) ReactionSpec() hooks.ReactionSpec                      { return s.spec }
func (s *stubReaction) React(_ *hooks.ReactionCtx) (hooks.ReactionResult, error) {
	return s.result, s.err
}

func TestResolveReactIntent_HookReturnsError(t *testing.T) {
	reactorID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	reactor := testutil.NewMockActor(reactorID)
	reactor.WithFeature(&stubReaction{err: errors.New("hook failed")})

	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{reactorID: reactor, initiatorID: testutil.NewMockActor(initiatorID)},
		bothInWorld(reactorID, initiatorID),
	)
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
	})
	if err == nil {
		t.Error("expected error when hook returns error")
	}
}

// positionsForOA sets up positions so CanReact returns true for TriggerAfterMove:
// reactor at (1,1), initiator moves FROM (2,1) [adjacent] TO (3,1) [not adjacent].
func positionsForOA(reactorID, initiatorID types.ActorID) (map[types.ActorID]types.Pos, types.Pos) {
	return map[types.ActorID]types.Pos{
		reactorID:   {X: 1, Y: 1},
		initiatorID: {X: 3, Y: 1},
	}, types.Pos{X: 2, Y: 1} // initiatorFromPos
}

func TestResolveReactIntent_CannotReact_Skips(t *testing.T) {
	reactorID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	reactor := testutil.NewMockActor(reactorID)
	// Hook doesn't cancel, but TriggerAfterAttack → CanReact returns false.
	reactor.WithFeature(&stubReaction{result: hooks.ReactionResult{Cancel: false}})

	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{reactorID: reactor, initiatorID: testutil.NewMockActor(initiatorID)},
		bothInWorld(reactorID, initiatorID),
	)
	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterAttack, // CanReact always false for this trigger
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 0 {
		t.Errorf("expected 0 events when CanReact=false, got %d", len(evts))
	}
}

func TestResolveReactIntent_Negate(t *testing.T) {
	reactorID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	reactor := testutil.NewMockActor(reactorID)
	reactor.WithFeature(&stubReaction{result: hooks.ReactionResult{Negate: true, NegateReason: "shield"}})

	positions, fromPos := positionsForOA(reactorID, initiatorID)
	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{reactorID: reactor, initiatorID: testutil.NewMockActor(initiatorID)},
		positions,
	)
	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
		InitiatorFromPos: fromPos,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) == 0 {
		t.Error("expected Negate and TurnBudgetSpent events")
	}
}

func TestResolveReactIntent_HookCancels(t *testing.T) {
	reactorID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	reactor := testutil.NewMockActor(reactorID)
	reactor.WithFeature(&stubReaction{result: hooks.ReactionResult{Cancel: true}})

	ctx := makeReactCtx(
		map[types.ActorID]*testutil.Actor{reactorID: reactor, initiatorID: testutil.NewMockActor(initiatorID)},
		bothInWorld(reactorID, initiatorID),
	)
	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 0 {
		t.Errorf("expected 0 events when hook cancels, got %d", len(evts))
	}
}
