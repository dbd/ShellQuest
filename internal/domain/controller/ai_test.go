package controller

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func newAIState(t *testing.T, aiID, targetID types.ActorID) (*state.State, *state.Factory) {
	t.Helper()
	f, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := f.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	ai, err := f.NewActor(map[string]any{"id": uint64(aiID), "hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("NewActor(ai): %v", err)
	}
	target, err := f.NewActor(map[string]any{"id": uint64(targetID), "hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("NewActor(target): %v", err)
	}
	s.Actors[aiID] = ai
	s.Actors[targetID] = target
	return s, f
}

func TestAIController_ID(t *testing.T) {
	c := NewAI(types.ActorID(3))
	if c.ID() != 3 {
		t.Errorf("expected ID=3, got %d", c.ID())
	}
}

func TestAIController_Reroll_AlwaysTrue(t *testing.T) {
	c := NewAI(1)
	if !c.Reroll("any reason") {
		t.Error("expected Reroll=true")
	}
}

func TestAIController_NextIntent_AttacksWhenAdjacent(t *testing.T) {
	aiID := types.ActorID(1)
	targetID := types.ActorID(2)
	s, _ := newAIState(t, aiID, targetID)

	// Place actors adjacent in the world.
	if err := s.World.PlaceActor(aiID, types.Pos{X: 5, Y: 5}); err != nil {
		t.Fatalf("PlaceActor ai: %v", err)
	}
	if err := s.World.PlaceActor(targetID, types.Pos{X: 6, Y: 5}); err != nil {
		t.Fatalf("PlaceActor target: %v", err)
	}

	c := NewAI(aiID)
	ctx := ControllerCtx{Sink: trace.NopSink{}}
	i, err := c.NextIntent(ctx, TurnCtx{ActorID: aiID, State: s})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	atk, ok := i.(intent.IntentAttack)
	if !ok {
		t.Fatalf("expected IntentAttack, got %T", i)
	}
	if atk.AttackerID != aiID {
		t.Errorf("AttackerID: expected %d, got %d", aiID, atk.AttackerID)
	}
	if atk.DefenderID != targetID {
		t.Errorf("DefenderID: expected %d, got %d", targetID, atk.DefenderID)
	}
}

func TestAIController_NextIntent_NilWhenNoTarget(t *testing.T) {
	aiID := types.ActorID(1)
	f, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, _ := f.NewState(state.StateConfig{})
	ai, _ := f.NewActor(map[string]any{"id": uint64(aiID), "hp": 10, "maxHp": 10})
	s.Actors[aiID] = ai

	c := NewAI(aiID)
	ctx := ControllerCtx{Sink: trace.NopSink{}}
	i, err := c.NextIntent(ctx, TurnCtx{ActorID: aiID, State: s})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if i != nil {
		t.Errorf("expected nil intent when no target, got %T", i)
	}
}

func TestAIController_NextIntent_NilWhenActorNotInWorld(t *testing.T) {
	aiID := types.ActorID(1)
	targetID := types.ActorID(2)
	s, _ := newAIState(t, aiID, targetID)

	// Place only target; AI actor has no world position.
	if err := s.World.PlaceActor(targetID, types.Pos{X: 6, Y: 5}); err != nil {
		t.Fatalf("PlaceActor target: %v", err)
	}

	c := NewAI(aiID)
	ctx := ControllerCtx{Sink: trace.NopSink{}}
	_, err := c.NextIntent(ctx, TurnCtx{ActorID: aiID, State: s})
	if err == nil {
		t.Error("expected error when AI actor not placed in world")
	}
}
