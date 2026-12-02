package class

import (
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/fixtures"
)

func newRage() *Rage {
	return NewRage(feature.Ctx{ClassKey: types.ClassBarbarian}).(*Rage)
}

func TestRage_BasicAccessors(t *testing.T) {
	r := newRage()
	if r.Type() != types.FeatureRage {
		t.Errorf("type: expected FeatureRage, got %v", r.Type())
	}
	if r.ID() == 0 {
		t.Error("ID: expected non-zero")
	}
	if r.Name() != "Rage" {
		t.Errorf("name: expected Rage, got %q", r.Name())
	}
	if r.ClassKey() != types.ClassBarbarian {
		t.Errorf("class key: expected ClassBarbarian, got %v", r.ClassKey())
	}
	if r.Cost() != types.CostBonusAction {
		t.Errorf("cost: expected CostBonusAction, got %v", r.Cost())
	}
}

func TestRage_ActivationSpec(t *testing.T) {
	r := newRage()
	a := &testutil.Actor{ActorID: 1}
	spec := r.ActivationSpec(a)
	if spec.Key != r.ID() {
		t.Error("activation spec key: expected feature ID")
	}
	if spec.Name != "Rage" {
		t.Errorf("activation spec name: expected Rage, got %q", spec.Name)
	}
	if spec.Cost != types.CostBonusAction {
		t.Errorf("activation spec cost: expected CostBonusAction")
	}
}

func TestRage_CanActivate_NoUses(t *testing.T) {
	r := newRage()
	// uses=0 by default; used=0; 0>=0 → error
	ctx := &hooks.ActivationCtx{Actor: &testutil.Actor{ActorID: 1}}
	if err := r.CanActivate(ctx); err == nil {
		t.Error("expected error when no uses remain")
	}
}

func TestRage_CanActivate_HasUses(t *testing.T) {
	r := newRage()
	a := &testutil.Actor{ActorID: 1, Classes: map[types.ClassKey]int{types.ClassBarbarian: 1}}
	a.WithResource(types.ResourceRage, types.Resource{Uses: 1, Used: 0})
	restCtx := &hooks.RestCtx{Actor: a, LongRest: true}
	_ = r.OnRest(restCtx)

	ctx := &hooks.ActivationCtx{Actor: a}
	if err := r.CanActivate(ctx); err != nil {
		t.Errorf("expected no error after rest, got %v", err)
	}
}

func TestRage_CanActivate_Refusals(t *testing.T) {
	plate, err := items.NewArmor(*fixtures.TemplatePlate())
	if err != nil {
		t.Fatalf("NewArmor: %v", err)
	}
	newBarbarian := func() *testutil.Actor {
		a := testutil.NewMockActor(1)
		a.Classes = map[types.ClassKey]int{types.ClassBarbarian: 1}
		a.WithResource(types.ResourceRage, types.Resource{Uses: 2, Used: 0})
		return a
	}

	raging := newBarbarian()
	_ = raging.Effs.Add(&types.Effect{Type: types.EffectRaging})
	if err := newRage().CanActivate(&hooks.ActivationCtx{Actor: raging}); err == nil || !strings.Contains(err.Error(), "already raging") {
		t.Errorf("while raging: want already-raging error, got %v", err)
	}

	armored := newBarbarian().WithArmor(plate)
	if err := newRage().CanActivate(&hooks.ActivationCtx{Actor: armored}); err == nil || !strings.Contains(err.Error(), "heavy armor") {
		t.Errorf("in heavy armor: want heavy-armor error, got %v", err)
	}

	if err := newRage().CanActivate(&hooks.ActivationCtx{Actor: newBarbarian()}); err != nil {
		t.Errorf("not raging, no armor: want no error, got %v", err)
	}
}

func TestRage_Activate(t *testing.T) {
	r := newRage()
	a := &testutil.Actor{ActorID: 42, Classes: map[types.ClassKey]int{types.ClassBarbarian: 1}}
	restCtx := &hooks.RestCtx{Actor: a}
	_ = r.OnRest(restCtx)

	ctx := &hooks.ActivationCtx{Actor: a}
	result, err := r.Activate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.ApplyEffects) != 1 {
		t.Fatalf("expected 1 effect, got %d", len(result.ApplyEffects))
	}
	if result.ApplyEffects[0].EffectType != types.EffectRaging {
		t.Errorf("effect type: expected EffectRaging, got %v", result.ApplyEffects[0].EffectType)
	}
	if result.ApplyEffects[0].TargetActorID != 42 {
		t.Errorf("target ID: expected 42, got %d", result.ApplyEffects[0].TargetActorID)
	}
}

func TestRage_OnRest_SetsUses(t *testing.T) {
	cases := []struct {
		level    int
		wantUses int
	}{
		{1, 2},
		{3, 3},
		{6, 4},
		{12, 5},
		{17, 6},
	}
	for _, tc := range cases {
		r := newRage()
		a := &testutil.Actor{
			ActorID: 1,
			Classes: map[types.ClassKey]int{types.ClassBarbarian: tc.level}}
		a.WithResource(types.ResourceRage, types.Resource{Uses: 1, Used: 0})
		restCtx := &hooks.RestCtx{Actor: a, LongRest: true}
		_ = r.OnRest(restCtx)

		ctx := &hooks.ActivationCtx{Actor: a}
		if err := r.CanActivate(ctx); err != nil {
			t.Errorf("level %d: expected %d uses, got error: %v", tc.level, tc.wantUses, err)
		}
	}
}

func TestRage_Use(t *testing.T) {
	r := newRage()
	a := &testutil.Actor{ActorID: 1, Classes: map[types.ClassKey]int{types.ClassBarbarian: 1}}
	a.WithResource(types.ResourceRage, types.Resource{Uses: 1, Used: 0})
	restCtx := &hooks.RestCtx{Actor: a, LongRest: true}
	_ = r.OnRest(restCtx)

	r.Use(&hooks.UseCtx{Actor: a})

	ctx := &hooks.ActivationCtx{Actor: a}
	if err := r.CanActivate(ctx); err != nil {
		t.Errorf("expected 1 use remaining after Use(), got error: %v", err)
	}
}

func TestRage_RegisterAll(t *testing.T) {
	reg := feature.NewRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f, err := reg.NewWithParams(types.FeatureRage, map[string]any{"id": 10}, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	if f.Type() != types.FeatureRage {
		t.Errorf("expected FeatureRage, got %v", f.Type())
	}
	if f.ID() != 10 {
		t.Errorf("expected %d, got %d", 10, f.ID())
	}
}

func TestRage_RegisterAll_DuplicateReturnsError(t *testing.T) {
	reg := feature.NewRegistry()
	_ = RegisterAll(reg)
	if err := RegisterAll(reg); err == nil {
		t.Error("expected error on duplicate RegisterAll")
	}
}
