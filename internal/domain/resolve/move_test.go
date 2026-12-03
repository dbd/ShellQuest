package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

func makeMoveCtx(positions map[types.ActorID]types.Pos) Ctx {
	w := TestWorld.NewDungeon()
	for id, pos := range positions {
		_ = w.PlaceActor(id, pos)
	}
	return Ctx{
		Sink:  trace.NopSink{},
		World: w,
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

func TestResolveMoveIntent_ActorNotInWorld(t *testing.T) {
	ctx := makeMoveCtx(map[types.ActorID]types.Pos{})
	_, err := ResolveMoveIntent(ctx, intent.IntentMove{
		TargetActorID: 1,
		TargetPos:     types.Pos{X: 1, Y: 1},
	})
	if err == nil {
		t.Error("expected error when actor not in world")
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
