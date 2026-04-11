package controller

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func newAIState(t *testing.T, aiID types.ActorID, targetIDs ...types.ActorID) (*state.State, *state.Factory) {
	t.Helper()
	f, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := f.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	ai, err := f.NewActor(map[string]any{"id": uint64(aiID), "hp": 10, "maxHp": 10, "groups": []types.GroupKey{types.GroupKeyGoblin}})
	if err != nil {
		t.Fatalf("NewActor(ai): %v", err)
	}
	s.Actors[aiID] = ai
	for _, targetID := range targetIDs {
		target, err := f.NewActor(map[string]any{"id": uint64(targetID), "hp": 10, "maxHp": 10, "groups": []types.GroupKey{types.GroupKeyAdventurer}})
		if err != nil {
			t.Fatalf("NewActor(target): %v", err)
		}
		s.Actors[targetID] = target
	}
	return s, f
}

func TestAIController_IsPlayer(t *testing.T) {
	c := NewAI(1)
	if c.IsPlayer() {
		t.Error("expected IsPlayer=false for AIController")
	}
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

func TestAIController_Act_EmitsAttackWhenAdjacent(t *testing.T) {
	aiID := types.ActorID(1)
	targetID := types.ActorID(2)
	s, _ := newAIState(t, aiID, targetID)
	if err := s.World.PlaceActor(aiID, types.Pos{X: 5, Y: 5}); err != nil {
		t.Fatalf("PlaceActor ai: %v", err)
	}
	if err := s.World.PlaceActor(targetID, types.Pos{X: 6, Y: 5}); err != nil {
		t.Fatalf("PlaceActor target: %v", err)
	}

	c := NewAI(aiID)
	var emitted []intent.Intent
	doneCalled := false
	ctx := ControllerCtx{
		Sink: trace.NopSink{},
		Emit: func(i intent.Intent) { emitted = append(emitted, i) },
		Done: func() { doneCalled = true },
	}
	if err := c.Act(ctx, TurnCtx{ActorID: aiID, State: s}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("expected 1 emitted intent, got %d", len(emitted))
	}
	atk, ok := emitted[0].(intent.IntentAttack)
	if !ok {
		t.Fatalf("expected IntentAttack, got %T", emitted[0])
	}
	if atk.DefenderID != targetID {
		t.Errorf("expected DefenderID=%d, got %d", targetID, atk.DefenderID)
	}
	if !doneCalled {
		t.Error("expected Done to be called")
	}
}

func TestAIController_Act_EmitsEndTurnWhenNoTarget(t *testing.T) {
	aiID := types.ActorID(1)
	s, _ := newAIState(t, aiID)
	if err := s.World.PlaceActor(aiID, types.Pos{X: 5, Y: 5}); err != nil {
		t.Fatalf("PlaceActor ai: %v", err)
	}

	c := NewAI(aiID)
	var emitted []intent.Intent
	ctx := ControllerCtx{
		Sink: trace.NopSink{},
		Emit: func(i intent.Intent) { emitted = append(emitted, i) },
		Done: func() {},
	}
	if err := c.Act(ctx, TurnCtx{ActorID: aiID, State: s}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("expected 1 emitted intent, got %d", len(emitted))
	}
	if _, ok := emitted[0].(intent.IntentEndTurn); !ok {
		t.Errorf("expected IntentEndTurn, got %T", emitted[0])
	}
}

func TestAIController_Act_ErrorWhenNotInWorld(t *testing.T) {
	aiID := types.ActorID(1)
	targetID := types.ActorID(2)
	s, _ := newAIState(t, aiID, targetID)
	if err := s.World.PlaceActor(targetID, types.Pos{X: 6, Y: 5}); err != nil {
		t.Fatalf("PlaceActor target: %v", err)
	}

	c := NewAI(aiID)
	ctx := ControllerCtx{
		Sink: trace.NopSink{},
		Emit: func(i intent.Intent) {},
		Done: func() {},
	}
	if err := c.Act(ctx, TurnCtx{ActorID: aiID, State: s}); err == nil {
		t.Error("expected error when AI actor not placed in world")
	}
}

func TestAIController_React_EmitsIntentReact(t *testing.T) {
	aiID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	s, _ := newAIState(t, aiID, initiatorID)
	aiPos := types.Pos{X: 5, Y: 5}
	initPos := types.Pos{X: 7, Y: 5}
	if err := s.World.PlaceActor(aiID, aiPos); err != nil {
		t.Fatalf("PlaceActor ai: %v", err)
	}
	if err := s.World.PlaceActor(initiatorID, initPos); err != nil {
		t.Fatalf("PlaceActor initiator: %v", err)
	}

	c := NewAI(aiID)
	var emitted []intent.Intent
	doneCalled := false
	ctx := ControllerCtx{
		Sink: trace.NopSink{},
		Emit: func(i intent.Intent) { emitted = append(emitted, i) },
		Done: func() { doneCalled = true },
	}
	rctx := hooks.ReactionCtx{
		Trigger:          types.TriggerAfterAttack,
		InitiatorActorID: initiatorID,
		ReactorActorID:   aiID,
	}
	if err := c.React(ctx, TurnCtx{ActorID: aiID, State: s}, rctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("expected 1 emitted intent, got %d", len(emitted))
	}
	ri, ok := emitted[0].(intent.IntentReact)
	if !ok {
		t.Fatalf("expected IntentReact, got %T", emitted[0])
	}
	if ri.ReactorActorID != aiID {
		t.Errorf("ReactorActorID: expected %d, got %d", aiID, ri.ReactorActorID)
	}
	if ri.ReactorPos != aiPos {
		t.Errorf("ReactorPos: expected %v, got %v", aiPos, ri.ReactorPos)
	}
	if ri.InitiatorPos != initPos {
		t.Errorf("InitiatorPos: expected %v, got %v", initPos, ri.InitiatorPos)
	}
	if !doneCalled {
		t.Error("expected Done to be called")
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
	pcID := types.ActorID(2)
	f, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, _ := f.NewState(state.StateConfig{})
	ai, _ := f.NewActor(map[string]any{"id": uint64(aiID), "hp": 10, "maxHp": 10})
	pc, _ := f.NewActor(map[string]any{"id": uint64(pcID), "hp": 10, "maxHp": 10})
	s.Actors[aiID] = ai
	s.Actors[pcID] = pc
	if err := s.World.PlaceActor(aiID, types.Pos{X: 2, Y: 2}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := s.World.PlaceActor(pcID, types.Pos{X: 4, Y: 4}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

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

func TestAIController_NextIntent_DeterministicTarget(t *testing.T) {
	aiID := types.ActorID(1)
	target1ID := types.ActorID(2)
	target2ID := types.ActorID(3)
	s, _ := newAIState(t, aiID, target1ID, target2ID)

	// Place only target; AI actor has no world position.
	if err := s.World.PlaceActor(aiID, types.Pos{X: 6, Y: 5}); err != nil {
		t.Fatalf("PlaceActor target: %v", err)
	}
	if err := s.World.PlaceActor(target1ID, types.Pos{X: 6, Y: 4}); err != nil {
		t.Fatalf("PlaceActor target: %v", err)
	}
	if err := s.World.PlaceActor(target2ID, types.Pos{X: 6, Y: 6}); err != nil {
		t.Fatalf("PlaceActor target: %v", err)
	}

	c := NewAI(aiID)
	ctx := ControllerCtx{Sink: trace.NopSink{}}
	first, err := c.NextIntent(ctx, TurnCtx{ActorID: aiID, State: s})
	if err != nil {
		t.Error("expected no error when AI actor placed in world")
	}
	if first.Name() != "IntentAttack" {
		t.Fatalf("expected IntentAttack, got: %s", first.Name())
	}
	ia := first.(intent.IntentAttack)
	if ia.DefenderID != target1ID {
		t.Fatalf("expected target to be 2, got: %d", ia.DefenderID)
	}
	for i := 0; i < 100; i++ {
		j, err := c.NextIntent(ctx, TurnCtx{ActorID: aiID, State: s})
		ja := j.(intent.IntentAttack)
		if err != nil {
			t.Error("expected no error when AI actor placed in world")
		}
		if ja.DefenderID != ia.DefenderID {
			t.Fatalf("non-deterministic: iteration %d got %v, want %v", i, j, first)

		}
	}
}
