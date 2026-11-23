package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newRecklessAttack() *RecklessAttack {
	return NewRecklessAttack(feature.Ctx{ClassKey: types.ClassBarbarian}).(*RecklessAttack)
}

func TestRecklessAttack_Accessors(t *testing.T) {
	f := newRecklessAttack()
	if f.Type() != types.FeatureRecklessAttack {
		t.Errorf("Type: want FeatureRecklessAttack, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: want non-zero")
	}
	if f.Name() != "RecklessAttack" {
		t.Errorf("Name: want %q, got %q", "RecklessAttack", f.Name())
	}
	if f.Priority() != 0 {
		t.Errorf("Priority: want 0, got %d", f.Priority())
	}
	if f.ClassKey() != types.ClassBarbarian {
		t.Errorf("ClassKey: want ClassBarbarian, got %v", f.ClassKey())
	}
	if f.Cost() != types.CostFree {
		t.Errorf("Cost: want CostFree, got %v", f.Cost())
	}
}

func TestRecklessAttack_ToParams(t *testing.T) {
	f := newRecklessAttack()
	p := f.ToParams()
	for _, key := range []string{"id", "class"} {
		if _, ok := p[key]; !ok {
			t.Errorf("ToParams: missing key %q", key)
		}
	}
}

func TestRecklessAttack_ActivationSpec(t *testing.T) {
	f := newRecklessAttack()
	a := testutil.NewMockActor(1)
	spec := f.ActivationSpec(a)
	if spec.Key != f.ID() {
		t.Error("ActivationSpec.Key: want feature ID")
	}
	if spec.Name != "Reckless Attack" {
		t.Errorf("ActivationSpec.Name: want %q, got %q", "Reckless Attack", spec.Name)
	}
	if spec.Cost != types.CostFree {
		t.Errorf("ActivationSpec.Cost: want CostFree, got %v", spec.Cost)
	}
	if spec.Target.Mode != targeting.TargetSelf {
		t.Errorf("ActivationSpec.Target.Mode: want TargetSelf, got %v", spec.Target.Mode)
	}
}

func TestRecklessAttack_CanActivate_UsedAttack(t *testing.T) {
	f := newRecklessAttack()
	a := testutil.NewMockActor(1)
	ctx := &hooks.ActivationCtx{Actor: a, Turn: &hooks.TurnCtx{UsedAttack: true}}
	if err := f.CanActivate(ctx); err == nil {
		t.Error("CanActivate: want error after first attack used")
	}
}

func TestRecklessAttack_CanActivate_FirstAttack(t *testing.T) {
	f := newRecklessAttack()
	a := testutil.NewMockActor(1)
	ctx := &hooks.ActivationCtx{Actor: a, Turn: &hooks.TurnCtx{UsedAttack: false}}
	if err := f.CanActivate(ctx); err != nil {
		t.Errorf("CanActivate: want nil before first attack, got %v", err)
	}
}

func TestRecklessAttack_Activate(t *testing.T) {
	f := newRecklessAttack()
	a := testutil.NewMockActor(5)
	result, err := f.Activate(&hooks.ActivationCtx{Actor: a})
	if err != nil {
		t.Fatalf("Activate: unexpected error: %v", err)
	}
	if len(result.ApplyEffects) != 1 {
		t.Fatalf("ApplyEffects: want 1, got %d", len(result.ApplyEffects))
	}
	if result.ApplyEffects[0].EffectType != types.EffectRecklessAttacking {
		t.Errorf("EffectType: want EffectRecklessAttacking, got %v", result.ApplyEffects[0].EffectType)
	}
	if result.ApplyEffects[0].TargetActorID != 5 {
		t.Errorf("TargetActorID: want 5, got %d", result.ApplyEffects[0].TargetActorID)
	}
}
