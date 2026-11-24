package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

// stubReaction is a local test-only implementation of hooks.Reaction.
type stubReaction struct {
	testutil.StubFeature
	spec   hooks.ReactionSpec
	result hooks.ReactionResult
	err    error
}

func (s *stubReaction) ReactionSpec() hooks.ReactionSpec { return s.spec }
func (s *stubReaction) React(_ *hooks.ReactionCtx) (hooks.ReactionResult, error) {
	return s.result, s.err
}

func newStubReaction(key types.FeatureKey) *stubReaction {
	return &stubReaction{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: key}}
}

// reactState places a reactor (with optional extra features) and an initiator.
// Both are real actors, so the reactor also has Opportunity Attack; stubs
// dispatch before it. A nil pos leaves that actor out of the world.
func reactState(t *testing.T, reactorPos, initiatorPos *types.Pos, feats ...*stubReaction) (*state.State, Ctx, types.ActorID, types.ActorID) {
	t.Helper()
	fac, s := newTestState(t)
	b := dummies.Actor().HP(20).Stats(types.Stats{Str: 10, Dex: 10})
	for _, f := range feats {
		b.Feature(f)
	}
	reactor, err := b.Build(fac)
	if err != nil {
		t.Fatalf("Build reactor: %v", err)
	}
	initiator, err := dummies.Actor().HP(20).Stats(types.Stats{Str: 10, Dex: 10}).Build(fac)
	if err != nil {
		t.Fatalf("Build initiator: %v", err)
	}
	for _, p := range []struct {
		a   *state.Actor
		pos *types.Pos
	}{{reactor, reactorPos}, {initiator, initiatorPos}} {
		if err := s.AddActor(p.a); err != nil {
			t.Fatalf("AddActor: %v", err)
		}
		if p.pos != nil {
			if err := s.World.PlaceActor(p.a.ID(), *p.pos); err != nil {
				t.Fatalf("PlaceActor: %v", err)
			}
		}
	}
	return s, stateCtx(s, testutil.FixedRNGVal{Val: 20}), reactor.ID(), initiator.ID()
}

func pos(x, y int) *types.Pos { return &types.Pos{X: x, Y: y} }

// Positions for an Opportunity Attack: the initiator moves from (2,1), adjacent
// to the reactor at (1,1), to (3,1), out of reach.
var (
	oaReactorPos   = pos(1, 1)
	oaInitiatorPos = pos(3, 1)
	oaFromPos      = types.Pos{X: 2, Y: 1}
)

func TestResolveReactIntent_ReactorNotFound(t *testing.T) {
	_, s := newTestState(t)
	_, err := ResolveReactIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentReact{
		ReactorActorID:   1,
		InitiatorActorID: 2,
	})
	if err == nil {
		t.Error("expected error when reactor not found")
	}
}

func TestResolveReactIntent_InitiatorNotFound(t *testing.T) {
	fac, s := newTestState(t)
	reactor := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 1, Y: 1})
	_, err := ResolveReactIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentReact{
		ReactorActorID:   reactor.ID(),
		InitiatorActorID: reactor.ID() + 1000,
	})
	if err == nil {
		t.Error("expected error when initiator not found")
	}
}

func TestResolveReactIntent_ReactorPosNotFound(t *testing.T) {
	_, ctx, reactorID, initiatorID := reactState(t, nil, nil)
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
	})
	if err == nil {
		t.Error("expected error when reactor position not found")
	}
}

func TestResolveReactIntent_InitiatorPosNotFound(t *testing.T) {
	_, ctx, reactorID, initiatorID := reactState(t, pos(1, 1), nil)
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
	})
	if err == nil {
		t.Error("expected error when initiator position not found")
	}
}

// TestResolveReactIntent_NoReactionApplies verifies a move that stays in reach
// produces no events: the reactor's Opportunity Attack can't react.
func TestResolveReactIntent_NoReactionApplies(t *testing.T) {
	_, ctx, reactorID, initiatorID := reactState(t, pos(1, 1), pos(2, 1))

	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
		InitiatorFromPos: types.Pos{X: 2, Y: 2},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 0 {
		t.Errorf("expected 0 events, got %d: %v", len(evts), evts)
	}
}

// TestResolveReactIntent_OpportunityAttack verifies the reactor's real
// Opportunity Attack fires when the initiator leaves its reach.
func TestResolveReactIntent_OpportunityAttack(t *testing.T) {
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)

	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
		InitiatorFromPos: oaFromPos,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var attacked, spentReaction bool
	for _, e := range evts {
		switch ev := e.(type) {
		case events.Attack:
			attacked = ev.AttackerID == reactorID && ev.DefenderID == initiatorID
		case events.TurnBudgetSpent:
			if ev.ActorID == reactorID && ev.Cost == types.CostReaction {
				spentReaction = true
			}
		}
	}
	if !attacked {
		t.Errorf("want an Attack from the reactor on the initiator, got %v", evts)
	}
	if !spentReaction {
		t.Errorf("want the reactor's reaction spent, got %v", evts)
	}
}

func TestResolveReactIntent_HookReturnsError(t *testing.T) {
	stub := newStubReaction("test.react.error")
	stub.err = errHook
	_, ctx, reactorID, initiatorID := reactState(t, pos(1, 1), pos(2, 1), stub)

	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
	})
	wantHookErr(t, err)
}

func TestResolveReactIntent_CannotReact_Skips(t *testing.T) {
	// Hook doesn't cancel, but TriggerAfterAttack → CanReact returns false.
	_, ctx, reactorID, initiatorID := reactState(t, pos(1, 1), pos(2, 1), newStubReaction("test.react.cannot"))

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
	stub := newStubReaction("test.react.negate")
	stub.result = hooks.ReactionResult{Negate: true, NegateReason: "shield"}
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos, stub)

	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
		InitiatorFromPos: oaFromPos,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var negated bool
	for _, e := range evts {
		if _, ok := e.(events.Negate); ok {
			negated = true
		}
	}
	if !negated {
		t.Errorf("expected a Negate event, got %v", evts)
	}
}

// TestResolveReactIntent_HookCancels verifies a cancelling hook adds nothing.
// The move stays in reach, so Opportunity Attack doesn't fire either.
func TestResolveReactIntent_HookCancels(t *testing.T) {
	stub := newStubReaction("test.react.cancel")
	stub.result = hooks.ReactionResult{Cancel: true}
	_, ctx, reactorID, initiatorID := reactState(t, pos(1, 1), pos(2, 1), stub)

	evts, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:   reactorID,
		InitiatorActorID: initiatorID,
		Trigger:          types.TriggerAfterMove,
		InitiatorFromPos: types.Pos{X: 2, Y: 2},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 0 {
		t.Errorf("expected 0 events when hook cancels, got %d", len(evts))
	}
}
