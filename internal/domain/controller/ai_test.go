package controller

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

func newAIState(t *testing.T, aiID types.ActorID, targetIDs ...types.ActorID) (*state.State, *state.Factory) {
	t.Helper()
	f, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := f.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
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

// TestAIController_React_TakesFirstAvailable: the AI skips a reaction that
// can't be used and takes the first one that can, for the event it was given.
func TestAIController_React_TakesFirstAvailable(t *testing.T) {
	refused := newOptionStub("test.option.refused", types.TriggerLeavesReach)
	refused.canErr = errors.New("refused")
	sc := newOptionsScene(t, dummies.Actor(), refused)
	oaID := optionsByName(ReactionOptions(sc.turn(), sc.leave))["Opportunity Attack"].ID

	var emitted []intent.Intent
	if err := NewAI(sc.reactorID).React(reactCtx(&emitted, nil), sc.turn(), sc.leave); err != nil {
		t.Fatalf("React: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("want one reaction, got %v", emitted)
	}
	ri := emitted[0].(intent.IntentReact)
	if ri.FeatureInstanceID != oaID || ri.ReactorActorID != sc.reactorID || ri.Event != events.Event(sc.leave) {
		t.Errorf("want Opportunity Attack by the reactor for the move, got %+v", ri)
	}
}

// TestAIController_React_SpellClassAndSlot: hit with Shield prepared, the AI
// casts it as the class it's prepared in, at the lowest slot it has left.
func TestAIController_React_SpellClassAndSlot(t *testing.T) {
	wizard := dummies.Actor().Class(types.ClassWizard, 1).
		PreparedSpells(types.ClassWizard, types.SpellShield).
		SpellSlots([10]int{1: 0, 2: 1})
	sc := newOptionsScene(t, wizard)
	var shield types.FeatureInstanceID
	for _, h := range hooks.Of[hooks.Reaction](sc.s.Actors[sc.reactorID].Hooks()) {
		if _, ok := h.(*feature.SpellReaction); ok {
			shield = h.ID()
		}
	}
	hit := events.Attack{AttackerID: sc.moverID, DefenderID: sc.reactorID, Roll: types.RollOutcome{Success: true}}

	var emitted []intent.Intent
	if err := NewAI(sc.reactorID).React(reactCtx(&emitted, nil), sc.turn(), hit); err != nil {
		t.Fatalf("React: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("want one reaction, got %v", emitted)
	}
	ri := emitted[0].(intent.IntentReact)
	if ri.SpellKey != types.SpellShield || ri.FeatureInstanceID != shield || ri.ClassKey != types.ClassWizard || ri.SlotLevel != 2 {
		t.Errorf("want Shield as Wizard at slot 2, got %+v", ri)
	}
}
