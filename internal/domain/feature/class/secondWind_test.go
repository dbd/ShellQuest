package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newSecondWind() *SecondWind {
	return NewSecondWind(feature.Ctx{ClassKey: types.ClassFighter}).(*SecondWind)
}

func actorWithSecondWind(id types.ActorID, level, uses, used int) *testutil.Actor {
	a := testutil.NewMockActor(id)
	a.Classes = map[types.ClassKey]int{types.ClassFighter: level}
	a.WithResource(types.Resource{Uses: uses, Used: used})
	return a
}

func TestSecondWind_Accessors(t *testing.T) {
	f := newSecondWind()
	if f.Type() != types.FeatureSecondWind {
		t.Errorf("Type: want FeatureSecondWind, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: want non-zero")
	}
	if f.Name() != "Second Wind" {
		t.Errorf("Name: want %q, got %q", "Second Wind", f.Name())
	}
	if f.Priority() != 0 {
		t.Errorf("Priority: want 0, got %d", f.Priority())
	}
	if f.ClassKey() != types.ClassFighter {
		t.Errorf("ClassKey: want ClassFighter, got %v", f.ClassKey())
	}
	if f.Cost() != types.CostBonusAction {
		t.Errorf("Cost: want CostBonusAction, got %v", f.Cost())
	}
}

func TestSecondWind_ToParams(t *testing.T) {
	f := newSecondWind()
	p := f.ToParams()
	for _, key := range []string{"id", "class"} {
		if _, ok := p[key]; !ok {
			t.Errorf("ToParams: missing key %q", key)
		}
	}
}

func TestSecondWind_ActivationSpec(t *testing.T) {
	f := newSecondWind()
	a := testutil.NewMockActor(1)
	spec := f.ActivationSpec(a)
	if spec.Key != f.ID() {
		t.Error("ActivationSpec.Key: want feature ID")
	}
	if spec.Name != "SecondWind" {
		t.Errorf("ActivationSpec.Name: want %q, got %q", "SecondWind", spec.Name)
	}
	if spec.Cost != types.CostBonusAction {
		t.Errorf("ActivationSpec.Cost: want CostBonusAction, got %v", spec.Cost)
	}
	if spec.Target.Mode != targeting.TargetSelf {
		t.Errorf("ActivationSpec.Target.Mode: want TargetSelf, got %v", spec.Target.Mode)
	}
}

func TestSecondWind_CanActivate_NoResource(t *testing.T) {
	f := newSecondWind()
	a := testutil.NewMockActor(1) // no resource set
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err == nil {
		t.Error("CanActivate: want error when resource is nil")
	}
}

func TestSecondWind_CanActivate_NoUses(t *testing.T) {
	f := newSecondWind()
	a := actorWithSecondWind(1, 1, 2, 2) // used=uses → none remaining
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err == nil {
		t.Error("CanActivate: want error when used >= uses")
	}
}

func TestSecondWind_CanActivate_HasUses(t *testing.T) {
	f := newSecondWind()
	a := actorWithSecondWind(1, 1, 2, 1) // used=1, uses=2 → 1 remaining
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err != nil {
		t.Errorf("CanActivate: want nil, got %v", err)
	}
}

func TestSecondWind_Activate(t *testing.T) {
	f := newSecondWind()
	a := actorWithSecondWind(7, 5, 1, 0)

	result, err := f.Activate(&hooks.ActivationCtx{Actor: a})
	if err != nil {
		t.Fatalf("Activate: unexpected error: %v", err)
	}
	if len(result.HealIntent) != 1 {
		t.Fatalf("HealIntent: want 1, got %d", len(result.HealIntent))
	}
	if result.HealIntent[0].TargetID != 7 {
		t.Errorf("HealIntent.TargetID: want 7, got %d", result.HealIntent[0].TargetID)
	}
}

func TestSecondWind_OnRest_Long(t *testing.T) {
	data := []struct {
		level    int
		wantUses int
	}{
		{1, 2},
		{3, 3},
		{9, 4},
		{20, 4},
	}
	for _, d := range data {
		f := newSecondWind()
		a := actorWithSecondWind(1, d.level, 0, 0)
		if err := f.OnRest(&hooks.RestCtx{Actor: a, LongRest: true}); err != nil {
			t.Fatalf("level %d: OnRest error: %v", d.level, err)
		}
		if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err != nil {
			t.Errorf("level %d: CanActivate after long rest: %v", d.level, err)
		}
	}
}

func TestSecondWind_OnRest_Short(t *testing.T) {
	f := newSecondWind()
	// used=2 → short rest decrements to 1 → still has uses
	a := actorWithSecondWind(1, 1, 2, 2)
	if err := f.OnRest(&hooks.RestCtx{Actor: a, LongRest: false}); err != nil {
		t.Fatalf("OnRest: %v", err)
	}
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err != nil {
		t.Errorf("CanActivate after short rest: want nil, got %v", err)
	}
}

func TestSecondWind_Use(t *testing.T) {
	f := newSecondWind()
	a := actorWithSecondWind(1, 1, 1, 0)

	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err != nil {
		t.Fatalf("pre-Use CanActivate: %v", err)
	}
	f.Use(&hooks.UseCtx{Actor: a})
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err == nil {
		t.Error("post-Use CanActivate: want error after use consumed")
	}
}
