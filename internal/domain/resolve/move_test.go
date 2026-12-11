package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

func makeMoveCtx(positions map[types.ActorID]types.Pos) Ctx {
	w := TestWorld.NewDungeon()
	for id, pos := range positions {
		_ = w.PlaceActor(id, pos)
	}
	return Ctx{
		Sink: trace.NopSink{},
		Area: w,
		TurnActorLookup: func(id types.ActorID) (TurnActor, bool) {
			return testutil.NewMockActor(id).WithMovement(30), true
		},
	}
}

func TestResolveMoveIntent_Adjacent(t *testing.T) {
	actorID := types.ActorID(1)
	from := types.Pos{X: 5, Y: 5}
	to := types.Pos{X: 6, Y: 5}

	ctx := makeMoveCtx(map[types.ActorID]types.Pos{actorID: from})
	evts, err := eventsOf(ResolveMoveIntent(ctx, intent.IntentMove{
		TargetActorID: actorID,
		TargetPos:     to,
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events (TurnBudgetSpent + Move), got %d", len(evts))
	}
	if _, ok := evts[0].(events.TurnBudgetSpent); !ok {
		t.Errorf("evts[0]: expected TurnBudgetSpent, got %T", evts[0])
	}
	mv, ok := evts[1].(events.Move)
	if !ok {
		t.Fatalf("evts[1]: expected Move, got %T", evts[1])
	}
	if !mv.TargetPos.Equals(to) {
		t.Errorf("Move.TargetPos: expected %v, got %v", to, mv.TargetPos)
	}
	if !mv.FromPos.Equals(from) {
		t.Errorf("Move.FromPos: expected %v, got %v", from, mv.FromPos)
	}
}

// TestResolveMoveIntent_DashCovers: after Dash is activated with base movement
// spent, a move uses Dash instead of spending movement.
func TestResolveMoveIntent_DashCovers(t *testing.T) {
	fac, s := newTestState(t)
	moved := types.TurnBudget{MovementUsed: types.DistanceFeet(30).Tiles()}
	a := addActor(t, fac, s, dummies.Actor().HP(20).MoveSpeed(30).Budget(moved), types.Pos{X: 1, Y: 1})
	ctx := stateCtx(s, testutil.FixedRNGVal{Val: 1})
	dashID := featureID(t, a, types.FeatureDash)

	route(t, s, ctx, intent.IntentActivate{TargetActorID: a.ID(), FeatureInstanceID: dashID})
	evts := route(t, s, ctx, intent.IntentMove{TargetActorID: a.ID(), TargetPos: types.Pos{X: 2, Y: 1}})
	if indexOfType[events.TurnBudgetSpent](evts) >= 0 {
		t.Errorf("want no movement spent, got %v", evts)
	}
	i := indexOfType[events.ActivateFeature](evts)
	if i < 0 {
		t.Fatalf("want Dash used, got %v", evts)
	}
	if got := evts[i].(events.ActivateFeature); got.InstanceID != dashID {
		t.Errorf("want ActivateFeature for Dash, got %+v", got)
	}
	if indexOfType[events.Move](evts) < 0 {
		t.Errorf("want the move made, got %v", evts)
	}
}

func TestResolveMoveIntent_ActorNotInArea(t *testing.T) {
	ctx := makeMoveCtx(map[types.ActorID]types.Pos{})
	_, err := ResolveMoveIntent(ctx, intent.IntentMove{
		TargetActorID: 1,
		TargetPos:     types.Pos{X: 1, Y: 1},
	})
	if err == nil {
		t.Error("expected error when actor not in area")
	}
}

func TestResolveMoveIntent_NonAdjacentTarget(t *testing.T) {
	actorID := types.ActorID(1)
	ctx := makeMoveCtx(map[types.ActorID]types.Pos{
		actorID: {X: 1, Y: 1},
	})
	_, err := ResolveMoveIntent(ctx, intent.IntentMove{
		TargetActorID: actorID,
		TargetPos:     types.Pos{X: 5, Y: 5},
	})
	if err == nil {
		t.Error("expected error for non-adjacent move")
	}
}
