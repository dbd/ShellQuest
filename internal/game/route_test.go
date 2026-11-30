package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestRoute_Attack(t *testing.T) {
	g, playerID, aiID := newCombatGame(t)
	res, err := g.Route(intent.IntentAttack{
		AttackerID: playerID,
		DefenderID: aiID,
		Cost:       []types.ActionCost{types.CostAction, types.CostAttack},
	})
	if err != nil {
		t.Fatalf("Route(IntentAttack): %v", err)
	}
	if len(res.Events) == 0 {
		t.Error("expected events from attack")
	}
}

func TestRoute_EndTurn(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	res, err := g.Route(intent.IntentEndTurn{TargetActorID: playerID})
	if err != nil {
		t.Fatalf("Route(IntentEndTurn): %v", err)
	}
	hasEndTurn := false
	for _, ev := range res.Events {
		if _, ok := ev.(events.TurnEnded); ok {
			hasEndTurn = true
		}
	}
	if !hasEndTurn {
		t.Error("expected TurnEnded event from IntentEndTurn")
	}
}

func TestRoute_Move(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	// Alice is at (1,1) — move to (2,1).
	res, err := g.Route(intent.IntentMove{
		TargetActorID: playerID,
		TargetPos:     types.Pos{X: 2, Y: 1},
	})
	if err != nil {
		t.Fatalf("Route(IntentMove): %v", err)
	}
	if len(res.Events) == 0 {
		t.Error("expected events from move")
	}
}

func TestRoute_UnknownIntent(t *testing.T) {
	g, _, _ := newCombatGame(t)
	_, err := g.Route(intent.IntentEffect{})
	if err == nil {
		t.Error("expected error for unknown intent")
	}
	if err != resolve.ErrUnknownIntent {
		t.Errorf("expected ErrUnknownIntent, got %v", err)
	}
}
