package feature_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func TestOpportunityAttack_Identity(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	if oa.Type() != types.FeatureOpportunityAttack {
		t.Errorf("Type: expected FeatureOpportunityAttack, got %v", oa.Type())
	}
	if oa.Name() != "Opportunity Attack" {
		t.Errorf("Name: expected 'Opportunity Attack', got %q", oa.Name())
	}
	if oa.ID() == types.InvalidFeatureInstanceID {
		t.Error("ID: expected non-zero instance ID")
	}
}

func TestOpportunityAttack_ReactionSpec(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	spec := oa.ReactionSpec()
	if spec.Trigger != types.TriggerAfterMove {
		t.Errorf("Trigger: expected TriggerAfterMove, got %v", spec.Trigger)
	}
	if spec.FeatureInstanceID != oa.ID() {
		t.Errorf("FeatureInstanceID: expected %v, got %v", oa.ID(), spec.FeatureInstanceID)
	}
	if spec.Name == "" {
		t.Error("Name: expected non-empty")
	}
}

func TestOpportunityAttack_CanReact(t *testing.T) {
	reactorPos := types.Pos{X: 0, Y: 0}
	adjacentPos := types.Pos{X: 1, Y: 0}
	farPos := types.Pos{X: 5, Y: 0}
	disengaged := testutil.NewMockActor(2)
	if err := disengaged.Effs.Add(&types.Effect{Type: types.EffectDisengaged}); err != nil {
		t.Fatalf("setup: %v", err)
	}

	cases := []struct {
		name      string
		trigger   types.ReactionTrigger
		initiator hooks.ReactionActor
		from, to  types.Pos
		wantOK    bool
	}{
		{"moves away from adjacent", types.TriggerAfterMove, testutil.NewMockActor(2), adjacentPos, farPos, true},
		{"was not adjacent", types.TriggerAfterMove, testutil.NewMockActor(2), farPos, adjacentPos, false},
		// Diagonal: still within reach after the move.
		{"still adjacent after move", types.TriggerAfterMove, testutil.NewMockActor(2), adjacentPos, types.Pos{X: 0, Y: 1}, false},
		{"mover is disengaged", types.TriggerAfterMove, disengaged, adjacentPos, farPos, false},
		{"wrong trigger", types.TriggerAfterAttack, testutil.NewMockActor(2), adjacentPos, farPos, false},
		{"no mover", types.TriggerAfterMove, nil, adjacentPos, farPos, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := &hooks.ReactionCtx{
				Trigger:          tc.trigger,
				ReactorActorID:   1,
				InitiatorActorID: 2,
				Initiator:        tc.initiator,
				ReactorPos:       reactorPos,
				InitiatorFromPos: tc.from,
				InitiatorPos:     tc.to,
			}
			err := feature.NewOpportunityAttack().CanReact(ctx)
			if tc.wantOK && err != nil {
				t.Errorf("CanReact: want nil, got %v", err)
			}
			if !tc.wantOK && err == nil {
				t.Error("CanReact: want an error, got nil")
			}
		})
	}
}

func TestOpportunityAttack_React_AfterMove(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	ctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		ReactorActorID:   types.ActorID(1),
		InitiatorActorID: types.ActorID(2),
	}
	result, err := oa.React(ctx)
	if err != nil {
		t.Fatalf("React: %v", err)
	}
	if result.Cancel {
		t.Error("expected Cancel=false for TriggerAfterMove")
	}
	if len(result.AttackIntent) != 1 {
		t.Fatalf("expected 1 AttackIntent, got %d", len(result.AttackIntent))
	}
	ai := result.AttackIntent[0]
	if ai.AttackerID != types.ActorID(1) {
		t.Errorf("AttackerID: expected 1, got %d", ai.AttackerID)
	}
	if ai.DefenderID != types.ActorID(2) {
		t.Errorf("DefenderID: expected 2, got %d", ai.DefenderID)
	}
	if ai.Cost != types.CostReaction {
		t.Errorf("Cost: expected CostReaction, got %v", ai.Cost)
	}
}

func TestOpportunityAttack_React_WrongTrigger(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	ctx := &hooks.ReactionCtx{
		Trigger: types.TriggerAfterAttack,
	}
	result, err := oa.React(ctx)
	if err != nil {
		t.Fatalf("React: %v", err)
	}
	if !result.Cancel {
		t.Error("expected Cancel=true for wrong trigger")
	}
}

func TestOpportunityAttack_ToParams_RoundTrip(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	origID := oa.ID()
	params := oa.ToParams()

	// Get the ID param.
	idParam, ok := params["id"]
	if !ok {
		t.Fatal("expected 'id' param")
	}
	got := idParam.Get().(uint64)
	if types.FeatureInstanceID(got) != origID {
		t.Errorf("id Get: expected %d, got %d", origID, got)
	}

	// Set a new ID.
	newID := types.NewFeatureInstanceID()
	idParam.Set(uint64(newID))
	if oa.ID() != newID {
		t.Errorf("id Set: expected %d, got %d", newID, oa.ID())
	}
}

func TestOpportunityAttack_ToParams_ZeroIDGetsNew(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	params := oa.ToParams()
	params["id"].Set(uint64(0))
	if oa.ID() == types.InvalidFeatureInstanceID {
		t.Error("expected non-zero ID after setting 0")
	}
}
