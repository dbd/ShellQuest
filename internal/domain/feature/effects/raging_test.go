package effects_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newRaging() *effects.Raging {
	return effects.NewRaging(types.NewFeatureInstanceID(), types.ClassBarbarian)
}

func TestRaging_BasicAccessors(t *testing.T) {
	r := newRaging()
	if r.Type() != types.FeatureRaging {
		t.Errorf("type: expected FeatureRaging, got %v", r.Type())
	}
	if r.ID() == 0 {
		t.Error("ID: expected non-zero")
	}
	if r.Name() != "Raging" {
		t.Errorf("name: expected Raging, got %q", r.Name())
	}
	if r.Priority() != 0 {
		t.Errorf("priority: expected 0, got %d", r.Priority())
	}
	if r.ClassKey() != types.ClassBarbarian {
		t.Errorf("class key: expected ClassBarbarian, got %v", r.ClassKey())
	}
}

func TestRaging_Dispel_WhenInactive(t *testing.T) {
	r := newRaging()
	// neither attacked nor targeted → should dispel
	result := r.Dispel()
	if result.InstanceID == 0 {
		t.Error("dispel: expected non-zero InstanceID when inactive")
	}
}

func TestRaging_Dispel_WhenInactive_Fields(t *testing.T) {
	r := newRaging()
	result := r.Dispel()
	if result.InstanceID != r.ID() {
		t.Errorf("dispel: InstanceID expected %v, got %v", r.ID(), result.InstanceID)
	}
	if result.Reason == "" {
		t.Error("dispel: expected non-empty Reason")
	}
}

func TestRaging_Dispel_WhenActive(t *testing.T) {
	// Create Raging via RegisterAll with target=true params to set attacked/targeted flags.
	reg := feature.NewRegistry()
	_ = effects.RegisterAll(reg)
	id := types.NewFeatureInstanceID()
	// passing "target":true sets both c.attacked and c.targeted via the factory
	params := map[string]any{"target": true}
	f, err := reg.NewWithParams(types.FeatureRaging, id, params, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	r := f.(*effects.Raging)
	result := r.Dispel()
	if result.InstanceID != 0 {
		t.Errorf("dispel: expected empty result when active, got InstanceID=%v", result.InstanceID)
	}
}

func TestRaging_ModifyIncomingDamage_Physical(t *testing.T) {
	cases := []struct {
		name       string
		dmgType    types.DamageType
		initial    int
		wantDamage int
	}{
		{"bludgeoning", types.DamageBludgeoning, 10, 5},
		{"piercing", types.DamagePiercing, 8, 4},
		{"slashing", types.DamageSlashing, 6, 3},
		{"fire (no halving)", types.DamageFire, 10, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRaging()
			ctx := &hooks.DamageCtx{
				DamageType: tc.dmgType,
				Damage:     tc.initial,
			}
			if err := r.ModifyIncomingDamage(ctx); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ctx.Damage != tc.wantDamage {
				t.Errorf("damage: expected %d, got %d", tc.wantDamage, ctx.Damage)
			}
		})
	}
}

func TestRaging_ModifyAttackDamage(t *testing.T) {
	cases := []struct {
		name       string
		level      int
		initial    int
		wantDamage int
	}{
		{"level 1 (+2)", 1, 0, 2},
		{"level 8 (+2)", 8, 0, 2},
		{"level 9 (+3)", 9, 0, 3},
		{"level 16 (+4)", 16, 0, 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRaging()
			attacker := &testutil.Actor{
				ActorID: 1,
				Classes: map[types.ClassKey]int{types.ClassBarbarian: tc.level},
			}
			ctx := &hooks.DamageCtx{
				Attacker: attacker,
				Damage:   tc.initial,
			}
			if err := r.ModifyAttackDamage(ctx); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ctx.Damage != tc.wantDamage {
				t.Errorf("level %d: expected damage %d, got %d", tc.level, tc.wantDamage, ctx.Damage)
			}
		})
	}
}

func TestRaging_RegisterAll(t *testing.T) {
	reg := feature.NewRegistry()
	if err := effects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	id := types.NewFeatureInstanceID()
	f, err := reg.NewWithParams(types.FeatureRaging, id, nil, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	if f.Type() != types.FeatureRaging {
		t.Errorf("expected FeatureRaging, got %v", f.Type())
	}
}

func TestRaging_RegisterAll_DuplicateReturnsError(t *testing.T) {
	reg := feature.NewRegistry()
	_ = effects.RegisterAll(reg)
	// second registration should fail (duplicate key)
	if err := effects.RegisterAll(reg); err == nil {
		t.Error("expected error on duplicate RegisterAll")
	}
}
