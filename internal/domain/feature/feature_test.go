package feature_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// --- stubs ---

// minFeature satisfies feature.Feature with no hook implementations.
type minFeature struct{ id types.FeatureInstanceID }

func (f *minFeature) Type() types.FeatureKey      { return types.FeatureRaging }
func (f *minFeature) ID() types.FeatureInstanceID { return f.id }
func (f *minFeature) Name() string                { return "min" }
func (f *minFeature) Priority() int               { return 0 }

// fullFeature satisfies feature.Feature and every hook interface tracked by Manager.Rebuild.
type fullFeature struct{ id types.FeatureInstanceID }

func (f *fullFeature) Type() types.FeatureKey      { return types.FeatureRaging }
func (f *fullFeature) ID() types.FeatureInstanceID { return f.id }
func (f *fullFeature) Name() string                { return "full" }
func (f *fullFeature) Priority() int               { return 0 }

// hooks.Feature (embedded in action/combat hooks)
// Action
func (f *fullFeature) BeforeAction(*hooks.ActionCtx) error { return nil }
func (f *fullFeature) AfterAction(*hooks.ActionCtx) error  { return nil }

// Combat
func (f *fullFeature) BeforeAttack(*hooks.AttackCtx) error          { return nil }
func (f *fullFeature) OnHit(*hooks.AttackCtx) error                 { return nil }
func (f *fullFeature) ModifyAttackingDamage(*hooks.DamageCtx) error { return nil }
func (f *fullFeature) ModifyIncomingDamage(*hooks.DamageCtx) error  { return nil }
func (f *fullFeature) BeforeDamage(*hooks.DamageCtx) error          { return nil }
func (f *fullFeature) AfterDamage(*hooks.DamageCtx) error           { return nil }

// Turn
func (f *fullFeature) OnTurnStart(*hooks.TurnCtx) error      { return nil }
func (f *fullFeature) OnTurnEnd(*hooks.TurnCtx) error        { return nil }
func (f *fullFeature) ModifyTurnBudget(*hooks.TurnCtx) error { return nil }

// Target
func (f *fullFeature) BeforeTarget(*hooks.TargetCtx) error { return nil }

// Activatable
func (f *fullFeature) ActivationSpec(types.ActorIdentity) hooks.ActivationSpec {
	return hooks.ActivationSpec{}
}
func (f *fullFeature) CanActivate(*hooks.ActivationCtx) error { return nil }
func (f *fullFeature) Activate(*hooks.ActivationCtx) (hooks.ActivationResult, error) {
	return hooks.ActivationResult{}, nil
}
func (f *fullFeature) Use() {}

// Roll hooks (no Feature embedding)
func (f *fullFeature) BeforeRoll(hooks.RollCtx)   {}
func (f *fullFeature) ModifyRoll(hooks.RollCtx)   {}
func (f *fullFeature) AfterRoll(hooks.RollResult) {}

// --- Registry ---

func TestRegistry_RegisterFactory_Success(t *testing.T) {
	reg := feature.NewRegistry()
	err := reg.RegisterFactory(types.FeatureRaging, func(id types.FeatureInstanceID, _ map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		return &minFeature{id: id}, nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestRegistry_RegisterFactory_CannotRegisterUnknown(t *testing.T) {
	reg := feature.NewRegistry()
	err := reg.RegisterFactory(types.FeatureUnknown, func(id types.FeatureInstanceID, _ map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		return &minFeature{id: id}, nil
	})
	if err == nil {
		t.Error("expected error for FeatureUnknown")
	}
}

func TestRegistry_RegisterFactory_Duplicate(t *testing.T) {
	reg := feature.NewRegistry()
	factory := func(id types.FeatureInstanceID, _ map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		return &minFeature{id: id}, nil
	}
	_ = reg.RegisterFactory(types.FeatureRaging, factory)
	if err := reg.RegisterFactory(types.FeatureRaging, factory); err == nil {
		t.Error("expected error for duplicate registration")
	}
}

func TestRegistry_NewWithParams_Success(t *testing.T) {
	reg := feature.NewRegistry()
	_ = reg.RegisterFactory(types.FeatureRaging, func(id types.FeatureInstanceID, _ map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		return &minFeature{id: id}, nil
	})
	id := types.NewFeatureInstanceID()
	f, err := reg.NewWithParams(types.FeatureRaging, id, nil, feature.Ctx{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if f.ID() != id {
		t.Errorf("expected ID %d, got %d", id, f.ID())
	}
}

func TestRegistry_NewWithParams_UnknownType(t *testing.T) {
	reg := feature.NewRegistry()
	_, err := reg.NewWithParams(types.FeatureRaging, 1, nil, feature.Ctx{})
	if err == nil {
		t.Error("expected error for unregistered type")
	}
}

// --- Manager ---

func TestManager_Add(t *testing.T) {
	m := feature.NewManager()
	f := &minFeature{id: 1}
	m.Add(f)
	if len(m.All()) != 1 {
		t.Errorf("expected 1 feature, got %d", len(m.All()))
	}
}

func TestManager_Remove_Found(t *testing.T) {
	m := feature.NewManager()
	f := &minFeature{id: 1}
	m.Add(f)
	if !m.Remove(1) {
		t.Error("expected true when removing existing feature")
	}
	if len(m.All()) != 0 {
		t.Errorf("expected 0 features, got %d", len(m.All()))
	}
}

func TestManager_Remove_NotFound(t *testing.T) {
	m := feature.NewManager()
	if m.Remove(99) {
		t.Error("expected false when removing non-existent feature")
	}
}

func TestManager_Has(t *testing.T) {
	m := feature.NewManager()
	f := &minFeature{id: 1}
	m.Add(f)
	if !m.Has(1) {
		t.Error("expected true for existing feature")
	}
	if m.Has(99) {
		t.Error("expected false for non-existent feature")
	}
}

func TestManager_Get(t *testing.T) {
	m := feature.NewManager()
	f := &minFeature{id: 1}
	m.Add(f)

	got, ok := m.Get(1)
	if !ok || got == nil {
		t.Error("expected to find feature by ID")
	}
	_, ok = m.Get(99)
	if ok {
		t.Error("expected not found for unknown ID")
	}
}

func TestManager_Rebuild_AllHooks(t *testing.T) {
	// fullFeature implements every hook — Rebuild should index it into every slice.
	m := feature.NewManager()
	f := &fullFeature{id: 1}
	m.Add(f) // triggers Rebuild

	checks := []struct {
		name string
		got  int
	}{
		{"BeforeAction", len(m.BeforeActionHooks())},
		{"AfterAction", len(m.AfterActionHooks())},
		{"BeforeAttack", len(m.BeforeAttackHooks())},
		{"OnHit", len(m.OnHitHooks())},
		{"ModifyAttackingDamage", len(m.ModifyAttackingDamageHooks())},
		{"ModifyIncomingDamage", len(m.ModifyIncomingDamageHooks())},
		{"BeforeDamage", len(m.BeforeDamageHooks())},
		{"AfterDamage", len(m.AfterDamageHooks())},
		{"OnTurnStart", len(m.OnTurnStartHooks())},
		{"OnTurnEnd", len(m.OnTurnEndHooks())},
		{"ModifyTurnBudget", len(m.ModifyTurnBudgetHooks())},
		{"BeforeTarget", len(m.BeforeTargetHooks())},
		{"Activatables", len(m.ActivatablesHooks())},
		{"BeforeRoll", len(m.BeforeRollHooks())},
		{"ModifyRoll", len(m.ModifyRollHooks())},
		{"AfterRoll", len(m.AfterRollHooks())},
	}
	for _, c := range checks {
		if c.got != 1 {
			t.Errorf("%s: expected 1, got %d", c.name, c.got)
		}
	}
}

func TestManager_Rebuild_ClearsOnRemove(t *testing.T) {
	m := feature.NewManager()
	f := &fullFeature{id: 1}
	m.Add(f)
	m.Remove(1)
	if len(m.BeforeActionHooks()) != 0 {
		t.Errorf("expected BeforeAction cleared after remove, got %d", len(m.BeforeActionHooks()))
	}
}

// Ensure unused import doesn't break compilation (targeting is used by ActivationSpec).
var _ targeting.Filter = targeting.FilterHostile
