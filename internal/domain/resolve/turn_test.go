package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

// stubTurnHooks implements OnTurnStart and OnTurnEnd, recording each call's
// TurnCtx and returning err.
type stubTurnHooks struct {
	testutil.StubFeature
	err            error
	started, ended *hooks.TurnCtx
}

func (s *stubTurnHooks) OnTurnStart(ctx *hooks.TurnCtx) error { s.started = ctx; return s.err }
func (s *stubTurnHooks) OnTurnEnd(ctx *hooks.TurnCtx) error   { s.ended = ctx; return s.err }

func newStubTurnHooks(err error) *stubTurnHooks {
	return &stubTurnHooks{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.turn.hooks"}, err: err}
}

func TestResolveStartTurnIntent(t *testing.T) {
	stub := newStubTurnHooks(nil)
	fac, s := newTestState(t)
	actor := addActor(t, fac, s, dummies.Actor().HP(20).Feature(stub), types.Pos{X: 1, Y: 1})

	res, err := ResolveStartTurnIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentStartTurn{ActorID: actor.ID(), TurnNumber: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := events.TurnStarted{ActorID: actor.ID(), TurnNumber: 3}
	if len(res.Events) != 1 || res.Events[0] != want || len(res.Next) != 0 {
		t.Errorf("want only %v, got %+v", want, res)
	}
	if stub.started == nil || stub.started.Actor.ID() != actor.ID() || stub.started.Turn != 3 {
		t.Errorf("want OnTurnStart called with the starting actor and turn 3, got %+v", stub.started)
	}
}

// TestTurnHookErrors_DontStopTheTurn: a failing start- or end-of-turn hook is
// logged, and the turn still starts or ends.
func TestTurnHookErrors_DontStopTheTurn(t *testing.T) {
	stub := newStubTurnHooks(errHook)
	fac, s := newTestState(t)
	actor := addActor(t, fac, s, dummies.Actor().HP(20).Feature(stub), types.Pos{X: 1, Y: 1})
	ctx := stateCtx(s, testutil.FixedRNGVal{Val: 20})

	start, err := ResolveStartTurnIntent(ctx, intent.IntentStartTurn{ActorID: actor.ID()})
	if err != nil || len(start.Events) != 1 {
		t.Errorf("start: want TurnStarted despite the hook error, got %+v, %v", start, err)
	}
	end, err := ResolveEndTurnIntent(ctx, intent.IntentEndTurn{TargetActorID: actor.ID()})
	if err != nil || len(end.Events) == 0 {
		t.Errorf("end: want TurnEnded despite the hook error, got %+v, %v", end, err)
	}
	if stub.started == nil || stub.ended == nil {
		t.Error("want both hooks called")
	}
}

func TestResolveStartTurnIntent_UnknownActor(t *testing.T) {
	_, s := newTestState(t)
	if _, err := ResolveStartTurnIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentStartTurn{ActorID: 999}); err == nil {
		t.Error("want an error for an unknown actor")
	}
}

func TestResolveEndTurnIntent(t *testing.T) {
	fac, s := newTestState(t)
	actor := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 1, Y: 1})
	actorID := actor.ID()

	evts, err := eventsOf(ResolveEndTurnIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentEndTurn{TargetActorID: actorID}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events (TurnEnded + TickEffects), got %d", len(evts))
	}
	te, ok := evts[0].(events.TurnEnded)
	if !ok {
		t.Fatalf("evts[0]: expected TurnEnded, got %T", evts[0])
	}
	if te.ActorID != actorID {
		t.Errorf("TurnEnded.ActorID: expected %d, got %d", actorID, te.ActorID)
	}
	tick, ok := evts[1].(events.TickEffects)
	if !ok {
		t.Fatalf("evts[1]: expected TickEffects, got %T", evts[1])
	}
	if tick.ActorID != actorID {
		t.Errorf("TickEffects.ActorID: expected %d, got %d", actorID, tick.ActorID)
	}
}

// TestResolveEndTurnIntent_TurnCtxFromBudget verifies that the TurnCtx passed
// to end-of-turn hooks comes from the actor's own turn budget.
func TestResolveEndTurnIntent_TurnCtxFromBudget(t *testing.T) {
	cases := []struct {
		name         string
		budget       types.TurnBudget
		wantAttack   bool
		wantMovement bool
	}{
		{"nothing used", types.TurnBudget{}, false, false},
		{"attacked", types.TurnBudget{AttacksUsed: 1}, true, false},
		{"moved", types.TurnBudget{MovementUsed: 2}, false, true},
		{"attacked and moved", types.TurnBudget{AttacksUsed: 1, MovementUsed: 2}, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := &testutil.StubDispel{StubFeature: testutil.StubFeature{
				FeatureID:  types.NewFeatureInstanceID(),
				FeatureKey: "test.turn.dispel",
			}}
			fac, s := newTestState(t)
			actor := addActor(t, fac, s, dummies.Actor().HP(20).Budget(tc.budget).Feature(stub), types.Pos{X: 1, Y: 1})

			if _, err := ResolveEndTurnIntent(stateCtx(s, testutil.FixedRNGVal{Val: 0}), intent.IntentEndTurn{TargetActorID: actor.ID()}); err != nil {
				t.Fatalf("ResolveEndTurnIntent: %v", err)
			}
			if stub.Got == nil {
				t.Fatal("Dispel hook was not called")
			}
			if stub.Got.UsedAttack != tc.wantAttack {
				t.Errorf("UsedAttack = %v, want %v", stub.Got.UsedAttack, tc.wantAttack)
			}
			if stub.Got.UsedMovement != tc.wantMovement {
				t.Errorf("UsedMovement = %v, want %v", stub.Got.UsedMovement, tc.wantMovement)
			}
		})
	}
}
