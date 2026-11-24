package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newActionSurge() *ActionSurge {
	return NewActionSurge(feature.Ctx{ClassKey: types.ClassFighter}).(*ActionSurge)
}

func actorWithActionSurge(id types.ActorID, level, uses, used int) *testutil.Actor {
	a := testutil.NewMockActor(id)
	a.Classes = map[types.ClassKey]int{types.ClassFighter: level}
	a.WithResource(types.Resource{Uses: uses, Used: used})
	return a
}

func TestActionSurge_Accessors(t *testing.T) {
	f := newActionSurge()
	if f.Type() != types.FeatureActionSurge {
		t.Errorf("Type: want FeatureActionSurge, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: want non-zero")
	}
	if f.Name() != "Action Surge" {
		t.Errorf("Name: want %q, got %q", "Action Surge", f.Name())
	}
	if f.Priority() != 0 {
		t.Errorf("Priority: want 0, got %d", f.Priority())
	}
	if f.ClassKey() != types.ClassFighter {
		t.Errorf("ClassKey: want ClassFighter, got %v", f.ClassKey())
	}
	if f.Cost() != types.CostFree {
		t.Errorf("Cost: want CostFree, got %v", f.Cost())
	}
}

func TestActionSurge_ToParams(t *testing.T) {
	f := newActionSurge()
	p := f.ToParams()
	for _, key := range []string{"id", "class"} {
		if _, ok := p[key]; !ok {
			t.Errorf("ToParams: missing key %q", key)
		}
	}
}

func TestActionSurge_ActivationSpec(t *testing.T) {
	f := newActionSurge()
	a := testutil.NewMockActor(1)
	spec := f.ActivationSpec(a)
	if spec.Key != f.ID() {
		t.Error("ActivationSpec.Key: want feature ID")
	}
	if spec.Name != "ActionSurge" {
		t.Errorf("ActivationSpec.Name: want %q, got %q", "ActionSurge", spec.Name)
	}
	if spec.Cost != types.CostFree {
		t.Errorf("ActivationSpec.Cost: want CostFree, got %v", spec.Cost)
	}
	if spec.Target.Mode != targeting.TargetSelf {
		t.Errorf("ActivationSpec.Target.Mode: want TargetSelf, got %v", spec.Target.Mode)
	}
}

func TestActionSurge_CanActivate_NoResource(t *testing.T) {
	f := newActionSurge()
	ctx := &hooks.ActivationCtx{Actor: testutil.NewMockActor(1)}
	if err := f.CanActivate(ctx); err == nil {
		t.Error("CanActivate: want error when resource is nil")
	}
}

func TestActionSurge_CanActivate_NoUses(t *testing.T) {
	f := newActionSurge()
	a := actorWithActionSurge(1, 2, 1, 1)
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err == nil {
		t.Error("CanActivate: want error when used >= uses")
	}
}

func TestActionSurge_CanActivate_HasUses(t *testing.T) {
	f := newActionSurge()
	a := actorWithActionSurge(1, 2, 1, 0)
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err != nil {
		t.Errorf("CanActivate: want nil, got %v", err)
	}
}

func TestActionSurge_Activate(t *testing.T) {
	f := newActionSurge()
	a := actorWithActionSurge(42, 2, 1, 0)

	result, err := f.Activate(&hooks.ActivationCtx{Actor: a})
	if err != nil {
		t.Fatalf("Activate: unexpected error: %v", err)
	}
	if len(result.ApplyEffects) != 1 {
		t.Fatalf("ApplyEffects: want 1, got %d", len(result.ApplyEffects))
	}
	if result.ApplyEffects[0].EffectType != types.EffectActionSurging {
		t.Errorf("EffectType: want EffectActionSurging, got %v", result.ApplyEffects[0].EffectType)
	}
	if result.ApplyEffects[0].TargetActorID != 42 {
		t.Errorf("TargetActorID: want 42, got %d", result.ApplyEffects[0].TargetActorID)
	}
}

func TestActionSurge_OnRest(t *testing.T) {
	data := []struct {
		level    int
		wantUses int
	}{
		{1, 0},
		{2, 1},
		{16, 1},
		{17, 2},
		{20, 2},
	}
	for _, d := range data {
		f := newActionSurge()
		a := actorWithActionSurge(1, d.level, 0, 1)
		if err := f.OnRest(&hooks.RestCtx{Actor: a}); err != nil {
			t.Fatalf("level %d: OnRest error: %v", d.level, err)
		}
		// uses should allow activation d.wantUses times
		for i := range d.wantUses {
			if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err != nil {
				t.Errorf("level %d: use %d/%d: CanActivate: %v", d.level, i+1, d.wantUses, err)
			}
			f.Use(&hooks.UseCtx{Actor: a})
		}
		if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err == nil {
			t.Errorf("level %d: want error after all %d uses consumed", d.level, d.wantUses)
		}
	}
}

func TestActionSurge_Use(t *testing.T) {
	f := newActionSurge()
	a := actorWithActionSurge(1, 2, 1, 0)

	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err != nil {
		t.Fatalf("pre-Use CanActivate: %v", err)
	}
	f.Use(&hooks.UseCtx{Actor: a})
	if err := f.CanActivate(&hooks.ActivationCtx{Actor: a}); err == nil {
		t.Error("post-Use CanActivate: want error after use consumed")
	}
}
