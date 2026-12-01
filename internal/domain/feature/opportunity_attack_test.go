package feature_test

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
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
	if oa.ID() == types.InvalidFeatureInstanceID {
		t.Error("ID: expected non-zero instance ID")
	}
}

func TestOpportunityAttack_ReactionSpec(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	spec := oa.ReactionSpecs(nil)[0]
	if spec.Trigger != types.TriggerLeavesReach {
		t.Errorf("Trigger: expected TriggerLeavesReach, got %v", spec.Trigger)
	}
	if spec.FeatureInstanceID != oa.ID() {
		t.Errorf("FeatureInstanceID: expected %v, got %v", oa.ID(), spec.FeatureInstanceID)
	}
	if spec.Name == "" {
		t.Error("Name: expected non-empty")
	}
}

// TestOpportunityAttack_CanReact verifies Opportunity Attack adds no
// conditions of its own: its trigger covers the SRD condition.
func TestOpportunityAttack_CanReact(t *testing.T) {
	if err := feature.NewOpportunityAttack().CanReact(&hooks.ReactionCtx{}); err != nil {
		t.Errorf("CanReact: want nil, got %v", err)
	}
}

func TestOpportunityAttack_React(t *testing.T) {
	oa := feature.NewOpportunityAttack()
	ctx := &hooks.ReactionCtx{
		ReactorActorID:   types.ActorID(1),
		InitiatorActorID: types.ActorID(2),
	}
	result, err := oa.React(ctx)
	if err != nil {
		t.Fatalf("React: %v", err)
	}
	if result.Cancel {
		t.Error("expected Cancel=false")
	}
	want := []intent.Intent{intent.IntentAttack{AttackerID: 1, DefenderID: 2}}
	if !reflect.DeepEqual(result.Next, want) {
		t.Errorf("want only %+v in Next, got %+v", want, result.Next)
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
