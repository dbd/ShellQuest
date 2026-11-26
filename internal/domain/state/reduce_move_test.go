package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestReduceMove(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	from := types.Pos{X: 5, Y: 5}
	to := types.Pos{X: 6, Y: 5}
	if err := s.World.PlaceActor(actorID, from); err != nil {
		t.Fatalf("PlaceActor: %v", err)
	}

	s.Reduce(reduceCtx(s), events.Move{TargetActorID: actorID, FromPos: from, TargetPos: to})

	got, ok := s.World.ActorPos[actorID]
	if !ok {
		t.Fatal("actor not found in world after move")
	}
	if !got.Equals(to) {
		t.Errorf("expected pos %v, got %v", to, got)
	}
}

func TestReduceMove_InvalidPos_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	from := types.Pos{X: 5, Y: 5}
	if err := s.World.PlaceActor(actorID, from); err != nil {
		t.Fatalf("PlaceActor: %v", err)
	}

	// Pos outside world bounds should not panic.
	outOfBounds := types.Pos{X: 999, Y: 999}
	s.Reduce(reduceCtx(s), events.Move{TargetActorID: actorID, FromPos: from, TargetPos: outOfBounds})
}
