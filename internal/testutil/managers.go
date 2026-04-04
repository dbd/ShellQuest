package testutil

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// MockFeatureManager satisfies the hook-method subset of feature.Manager
// without importing the feature package. Add accepts any value and
// type-asserts it against each hook interface.
type MockFeatureManager struct {
	beforeAction          []hooks.BeforeAction
	afterAction           []hooks.AfterAction
	beforeAttack          []hooks.BeforeAttack
	onHit                 []hooks.OnHit
	modifyAttackingDamage []hooks.ModifyAttackingDamage
	modifyIncomingDamage  []hooks.ModifyIncomingDamage
	beforeDamage          []hooks.BeforeDamage
	afterDamage           []hooks.AfterDamage
	onTurnStart           []hooks.OnTurnStart
	onTurnEnd             []hooks.OnTurnEnd
	modifyTurnBudget      []hooks.ModifyTurnBudget
	beforeTarget          []hooks.BeforeTarget
	activatables          []hooks.Activatable
	reactions             []hooks.Reaction
	beforeRoll            []hooks.BeforeRoll
	modifyRoll            []hooks.ModifyRoll
	afterRoll             []hooks.AfterRoll
	modifyAC              []hooks.ModifyAC
	dispel                []hooks.Dispel
}

// Add type-asserts v against every hook interface and appends to matching slices.
func (m *MockFeatureManager) Add(v any) {
	if h, ok := v.(hooks.BeforeAction); ok {
		m.beforeAction = append(m.beforeAction, h)
	}
	if h, ok := v.(hooks.AfterAction); ok {
		m.afterAction = append(m.afterAction, h)
	}
	if h, ok := v.(hooks.BeforeAttack); ok {
		m.beforeAttack = append(m.beforeAttack, h)
	}
	if h, ok := v.(hooks.OnHit); ok {
		m.onHit = append(m.onHit, h)
	}
	if h, ok := v.(hooks.ModifyAttackingDamage); ok {
		m.modifyAttackingDamage = append(m.modifyAttackingDamage, h)
	}
	if h, ok := v.(hooks.ModifyIncomingDamage); ok {
		m.modifyIncomingDamage = append(m.modifyIncomingDamage, h)
	}
	if h, ok := v.(hooks.BeforeDamage); ok {
		m.beforeDamage = append(m.beforeDamage, h)
	}
	if h, ok := v.(hooks.AfterDamage); ok {
		m.afterDamage = append(m.afterDamage, h)
	}
	if h, ok := v.(hooks.OnTurnStart); ok {
		m.onTurnStart = append(m.onTurnStart, h)
	}
	if h, ok := v.(hooks.OnTurnEnd); ok {
		m.onTurnEnd = append(m.onTurnEnd, h)
	}
	if h, ok := v.(hooks.ModifyTurnBudget); ok {
		m.modifyTurnBudget = append(m.modifyTurnBudget, h)
	}
	if h, ok := v.(hooks.BeforeTarget); ok {
		m.beforeTarget = append(m.beforeTarget, h)
	}
	if h, ok := v.(hooks.Activatable); ok {
		m.activatables = append(m.activatables, h)
	}
	if h, ok := v.(hooks.BeforeRoll); ok {
		m.beforeRoll = append(m.beforeRoll, h)
	}
	if h, ok := v.(hooks.ModifyRoll); ok {
		m.modifyRoll = append(m.modifyRoll, h)
	}
	if h, ok := v.(hooks.AfterRoll); ok {
		m.afterRoll = append(m.afterRoll, h)
	}
	if h, ok := v.(hooks.ModifyAC); ok {
		m.modifyAC = append(m.modifyAC, h)
	}
	if h, ok := v.(hooks.Reaction); ok {
		m.reactions = append(m.reactions, h)
	}
	if h, ok := v.(hooks.Dispel); ok {
		m.dispel = append(m.dispel, h)
	}
}

func (m *MockFeatureManager) BeforeActionHooks() []hooks.BeforeAction { return m.beforeAction }
func (m *MockFeatureManager) AfterActionHooks() []hooks.AfterAction   { return m.afterAction }

func (m *MockFeatureManager) BeforeAttackHooks() []hooks.BeforeAttack { return m.beforeAttack }
func (m *MockFeatureManager) OnHitHooks() []hooks.OnHit               { return m.onHit }
func (m *MockFeatureManager) ModifyAttackingDamageHooks() []hooks.ModifyAttackingDamage {
	return m.modifyAttackingDamage
}
func (m *MockFeatureManager) ModifyIncomingDamageHooks() []hooks.ModifyIncomingDamage {
	return m.modifyIncomingDamage
}
func (m *MockFeatureManager) BeforeDamageHooks() []hooks.BeforeDamage { return m.beforeDamage }
func (m *MockFeatureManager) AfterDamageHooks() []hooks.AfterDamage   { return m.afterDamage }

func (m *MockFeatureManager) OnTurnStartHooks() []hooks.OnTurnStart { return m.onTurnStart }
func (m *MockFeatureManager) OnTurnEndHooks() []hooks.OnTurnEnd     { return m.onTurnEnd }
func (m *MockFeatureManager) ModifyTurnBudgetHooks() []hooks.ModifyTurnBudget {
	return m.modifyTurnBudget
}

func (m *MockFeatureManager) BeforeTargetHooks() []hooks.BeforeTarget { return m.beforeTarget }

func (m *MockFeatureManager) ActivatablesHooks() []hooks.Activatable { return m.activatables }
func (m *MockFeatureManager) ReactionHooks() []hooks.Reaction        { return m.reactions }

func (m *MockFeatureManager) BeforeRollHooks() []hooks.BeforeRoll { return m.beforeRoll }
func (m *MockFeatureManager) ModifyRollHooks() []hooks.ModifyRoll { return m.modifyRoll }
func (m *MockFeatureManager) AfterRollHooks() []hooks.AfterRoll   { return m.afterRoll }
func (m *MockFeatureManager) ModifyACHooks() []hooks.ModifyAC     { return m.modifyAC }
func (m *MockFeatureManager) DispelHooks() []hooks.Dispel         { return m.dispel }

// MockEffectManager satisfies the subset of effect.Manager used in tests
// without importing the effect package.
type MockEffectManager struct {
	effects []*types.Effect
}

func (m *MockEffectManager) Add(e *types.Effect) {
	if e.Concentration {
		m.RemoveConcentration()
	}
	m.effects = append(m.effects, e)
}

func (m *MockEffectManager) Has(t types.EffectType) bool {
	for _, e := range m.effects {
		if e.Type == t {
			return true
		}
	}
	return false
}

func (m *MockEffectManager) HasAny(t []types.EffectType) bool {
	return slices.ContainsFunc(t, func(e types.EffectType) bool {
		return m.Has(e)
	})
}

func (m *MockEffectManager) All() []*types.Effect { return m.effects }

func (m *MockEffectManager) RemoveConcentration() int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].Concentration {
			m.effects = append(m.effects[:i], m.effects[i+1:]...)
			removed++
		}
	}
	return removed
}
