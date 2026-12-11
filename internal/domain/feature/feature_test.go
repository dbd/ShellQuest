package feature

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// --- stubs ---

// minFeature satisfies Feature with no hook implementations.
type minFeature struct{ id types.FeatureInstanceID }

func (f *minFeature) Type() types.FeatureKey      { return types.FeatureRaging }
func (f *minFeature) ID() types.FeatureInstanceID { return f.id }
func (f *minFeature) Name() string                { return "min" }
func (f *minFeature) ToParams() types.Params      { return nil }

// fullFeature satisfies Feature and every hook interface.
type fullFeature struct{ id types.FeatureInstanceID }

func (f *fullFeature) Type() types.FeatureKey      { return types.FeatureRaging }
func (f *fullFeature) ID() types.FeatureInstanceID { return f.id }
func (f *fullFeature) Name() string                { return "full" }
func (f *fullFeature) ToParams() types.Params      { return nil }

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
func (f *fullFeature) OnTurnStart(*hooks.TurnCtx) error { return nil }
func (f *fullFeature) OnTurnEnd(*hooks.TurnCtx) error   { return nil }

// Usage
func (f *fullFeature) ModifyActionUsage(*hooks.TurnCtx, types.ActionType) bool { return false }
func (f *fullFeature) ModifyMovementUsage(*hooks.TurnCtx) bool                 { return false }
func (f *fullFeature) Cost() types.ActionCost                                  { return types.CostFree }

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
func (f *fullFeature) Use(ctx *hooks.UseCtx) {}

// Roll hooks
func (f *fullFeature) BeforeRoll(*hooks.RollContext) roll.BeforeRoll { return nil }
func (f *fullFeature) ModifyRoll(*hooks.RollContext) roll.ModifyRoll { return nil }
func (f *fullFeature) AfterRoll(*hooks.RollContext) roll.AfterRoll   { return nil }

// --- Registry ---

func TestRegistry_RegisterFactory_Success(t *testing.T) {
	reg := NewRegistry()
	err := reg.RegisterFactory(types.FeatureRaging, func(_ map[string]any, ctx Ctx) (Feature, error) {
		return &minFeature{}, nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestRegistry_RegisterFactory_CannotRegisterUnknown(t *testing.T) {
	reg := NewRegistry()
	err := reg.RegisterFactory(types.FeatureUnknown, func(_ map[string]any, ctx Ctx) (Feature, error) {
		return &minFeature{}, nil
	})
	if err == nil {
		t.Error("expected error for FeatureUnknown")
	}
}

func TestRegistry_RegisterFactory_Duplicate(t *testing.T) {
	reg := NewRegistry()
	factory := func(_ map[string]any, ctx Ctx) (Feature, error) {
		return &minFeature{}, nil
	}
	_ = reg.RegisterFactory(types.FeatureRaging, factory)
	if err := reg.RegisterFactory(types.FeatureRaging, factory); err == nil {
		t.Error("expected error for duplicate registration")
	}
}

func TestRegistry_NewWithParams_Success(t *testing.T) {
	reg := NewRegistry()
	_ = reg.RegisterFactory(types.FeatureRaging, func(_ map[string]any, ctx Ctx) (Feature, error) {
		return &minFeature{}, nil
	})
	_, err := reg.NewWithParams(types.FeatureRaging, nil, Ctx{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestRegistry_NewWithParams_UnknownType(t *testing.T) {
	reg := NewRegistry()
	_, err := reg.NewWithParams(types.FeatureRaging, nil, Ctx{})
	if err == nil {
		t.Error("expected error for unregistered type")
	}
}

// --- Manager ---

func TestManager_Add(t *testing.T) {
	m := NewManager()
	f := &minFeature{id: 1}
	m.Add(f)
	if len(m.All()) != 1 {
		t.Errorf("expected 1 feature, got %d", len(m.All()))
	}
}

func TestManager_Remove_Found(t *testing.T) {
	m := NewManager()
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
	m := NewManager()
	if m.Remove(99) {
		t.Error("expected false when removing non-existent feature")
	}
}

func TestManager_Has(t *testing.T) {
	m := NewManager()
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
	m := NewManager()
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

func TestManager_GetType(t *testing.T) {
	m := NewManager()
	m.Add(&minFeature{id: 1})
	m.Add(&minFeature{id: 2})

	got, ok := m.GetType(types.FeatureRaging)
	if !ok || got.ID() != 1 {
		t.Errorf("want the first feature with the key, got %v, %v", got, ok)
	}
	if _, ok := m.GetType(types.FeatureDash); ok {
		t.Error("expected not found for unknown key")
	}
}

func hookProviders(m Manager) []hooks.Feature {
	var out []hooks.Feature
	for _, f := range m.All() {
		out = append(out, f)
	}
	return out
}

func TestManager_HooksOf_AllHooks(t *testing.T) {
	m := NewManager()
	m.Add(&fullFeature{id: 1})
	hs := hookProviders(m)

	checks := []struct {
		name string
		got  int
	}{
		{"BeforeAction", len(hooks.Of[hooks.BeforeAction](hs))},
		{"AfterAction", len(hooks.Of[hooks.AfterAction](hs))},
		{"BeforeAttack", len(hooks.Of[hooks.BeforeAttack](hs))},
		{"OnHit", len(hooks.Of[hooks.OnHit](hs))},
		{"ModifyAttackingDamage", len(hooks.Of[hooks.ModifyAttackingDamage](hs))},
		{"ModifyIncomingDamage", len(hooks.Of[hooks.ModifyIncomingDamage](hs))},
		{"BeforeDamage", len(hooks.Of[hooks.BeforeDamage](hs))},
		{"AfterDamage", len(hooks.Of[hooks.AfterDamage](hs))},
		{"OnTurnStart", len(hooks.Of[hooks.OnTurnStart](hs))},
		{"OnTurnEnd", len(hooks.Of[hooks.OnTurnEnd](hs))},
		{"ModifyActionUsage", len(hooks.Of[hooks.ModifyActionUsage](hs))},
		{"ModifyMovementUsage", len(hooks.Of[hooks.ModifyMovementUsage](hs))},
		{"BeforeTarget", len(hooks.Of[hooks.BeforeTarget](hs))},
		{"Usable", len(hooks.Of[hooks.Usable](hs))},
		{"Activatable", len(hooks.Of[hooks.Activatable](hs))},
		{"BeforeRoll", len(hooks.Of[hooks.BeforeRoll](hs))},
		{"ModifyRoll", len(hooks.Of[hooks.ModifyRoll](hs))},
		{"AfterRoll", len(hooks.Of[hooks.AfterRoll](hs))},
	}
	for _, c := range checks {
		if c.got != 1 {
			t.Errorf("%s: expected 1, got %d", c.name, c.got)
		}
	}
}

func TestManager_HooksOf_AfterRemove(t *testing.T) {
	m := NewManager()
	m.Add(&fullFeature{id: 1})
	m.Remove(1)
	if got := len(hooks.Of[hooks.BeforeAction](hookProviders(m))); got != 0 {
		t.Errorf("expected no BeforeAction hooks after remove, got %d", got)
	}
}

// Ensure unused import doesn't break compilation (targeting is used by ActivationSpec).
var _ targeting.Filter = targeting.FilterHostile
