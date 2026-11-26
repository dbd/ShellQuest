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
	first, second := types.FeatureInstanceID(11), types.FeatureInstanceID(12)
	if err := c.React(ctx, TurnCtx{ActorID: aiID, State: s}, rctx, []types.FeatureInstanceID{first, second}); err != nil {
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
	if ri.FeatureInstanceID != first {
		t.Errorf("FeatureInstanceID: expected the first option %d, got %d", first, ri.FeatureInstanceID)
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

func TestAIController_React_NoOptions(t *testing.T) {
	aiID := types.ActorID(1)
	initiatorID := types.ActorID(2)
	s, _ := newAIState(t, aiID, initiatorID)

	c := NewAI(aiID)
	var emitted []intent.Intent
	doneCalled := false
	ctx := ControllerCtx{
		Sink: trace.NopSink{},
		Emit: func(i intent.Intent) { emitted = append(emitted, i) },
		Done: func() { doneCalled = true },
	}
	rctx := hooks.ReactionCtx{Trigger: types.TriggerAfterMove, InitiatorActorID: initiatorID, ReactorActorID: aiID}
	if err := c.React(ctx, TurnCtx{ActorID: aiID, State: s}, rctx, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emitted) != 0 {
		t.Errorf("expected no intent without options, got %v", emitted)
	}
	if !doneCalled {
		t.Error("expected Done to be called")
	}
}

func TestAIController_Act_ChecksAttackerID(t *testing.T) {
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
	ctx := ControllerCtx{
		Sink: trace.NopSink{},
		Emit: func(i intent.Intent) { emitted = append(emitted, i) },
		Done: func() {},
	}
	if err := c.Act(ctx, TurnCtx{ActorID: aiID, State: s}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	atk, ok := emitted[0].(intent.IntentAttack)
	if !ok {
		t.Fatalf("expected IntentAttack, got %T", emitted[0])
	}
	if atk.AttackerID != aiID {
		t.Errorf("AttackerID: expected %d, got %d", aiID, atk.AttackerID)
	}
}

func TestAIController_Act_DeterministicTarget(t *testing.T) {
	aiID := types.ActorID(1)
	target1ID := types.ActorID(2)
	target2ID := types.ActorID(3)
	s, _ := newAIState(t, aiID, target1ID, target2ID)
	if err := s.World.PlaceActor(aiID, types.Pos{X: 6, Y: 5}); err != nil {
		t.Fatalf("PlaceActor ai: %v", err)
	}
	if err := s.World.PlaceActor(target1ID, types.Pos{X: 6, Y: 4}); err != nil {
		t.Fatalf("PlaceActor target1: %v", err)
	}
	if err := s.World.PlaceActor(target2ID, types.Pos{X: 6, Y: 6}); err != nil {
		t.Fatalf("PlaceActor target2: %v", err)
	}

	act := func() intent.IntentAttack {
		var emitted intent.Intent
		ctx := ControllerCtx{
			Sink: trace.NopSink{},
			Emit: func(i intent.Intent) { emitted = i },
			Done: func() {},
		}
		if err := NewAI(aiID).Act(ctx, TurnCtx{ActorID: aiID, State: s}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		ia, ok := emitted.(intent.IntentAttack)
		if !ok {
			t.Fatalf("expected IntentAttack, got %T", emitted)
		}
		return ia
	}

	first := act()
	if first.DefenderID != target1ID {
		t.Fatalf("expected target1ID=%d, got %d", target1ID, first.DefenderID)
	}
	for i := 0; i < 100; i++ {
		ia := act()
		if ia.DefenderID != first.DefenderID {
			t.Fatalf("non-deterministic: iteration %d got %d, want %d", i, ia.DefenderID, first.DefenderID)
		}
	}
}
