package feature_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestOpportunityAttack_Identity(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	if oa.Type() != types.FeatureOpportunityAttack {
		t.Errorf("Type: expected FeatureOpportunityAttack, got %v", oa.Type())
	}
	if oa.Name() != "Opportunity Attack" {
		t.Errorf("Name: expected 'Opportunity Attack', got %q", oa.Name())
	}
	if oa.Priority() != 0 {
		t.Errorf("Priority: expected 0, got %d", oa.Priority())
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
