package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func NewManager() *manager {
	return &manager{all: []Feature{}}
}

// FeatureSet holds features with pre-indexed hook slices for performance
type Manager interface {
	Add(f Feature)
	Remove(id types.FeatureInstanceID) bool
	Has(id types.FeatureInstanceID) bool
	HasType(key types.FeatureKey) bool
	Get(id types.FeatureInstanceID) (Feature, bool)
	Rebuild()
	All() []Feature

	BeforeActionHooks() []hooks.BeforeAction
	AfterActionHooks() []hooks.AfterAction

	BeforeAttackHooks() []hooks.BeforeAttack
	OnHitHooks() []hooks.OnHit
	ModifyAttackingDamageHooks() []hooks.ModifyAttackingDamage
	ModifyIncomingDamageHooks() []hooks.ModifyIncomingDamage
	BeforeDamageHooks() []hooks.BeforeDamage
	AfterDamageHooks() []hooks.AfterDamage

	OnTurnStartHooks() []hooks.OnTurnStart
	OnTurnEndHooks() []hooks.OnTurnEnd
	ModifyTurnBudgetHooks() []hooks.ModifyTurnBudget
	OnRestHooks() []hooks.OnRest

	BeforeTargetHooks() []hooks.BeforeTarget

	ActivatablesHooks() []hooks.Activatable
	ReactionHooks() []hooks.Reaction

	BeforeRollHooks() []hooks.BeforeRoll
	ModifyRollHooks() []hooks.ModifyRoll
	AfterRollHooks() []hooks.AfterRoll

	ModifyACHooks() []hooks.ModifyAC

	DispelHooks() []hooks.Dispel

	Saveables() []types.Saveable

	ConcentrationHook() hooks.ConcentrationCheck
}

type manager struct {
	all []Feature

	// Pre-indexed hook slices (populated via Rebuild())
	// Type assertions happen at rebuild time, not in hot path

	// Action hooks
	BeforeAction []hooks.BeforeAction
	AfterAction  []hooks.AfterAction

	// Combat hooks (defined in hooks package to avoid cycles)
	BeforeAttack          []hooks.BeforeAttack
	OnHit                 []hooks.OnHit
	ModifyAttackingDamage []hooks.ModifyAttackingDamage
	ModifyIncomingDamage  []hooks.ModifyIncomingDamage
	BeforeDamage          []hooks.BeforeDamage
	AfterDamage           []hooks.AfterDamage

	// Turn hooks
	OnTurnStart      []hooks.OnTurnStart
	OnTurnEnd        []hooks.OnTurnEnd
	ModifyTurnBudget []hooks.ModifyTurnBudget
	OnRest           []hooks.OnRest

	// Targeting hooks
	BeforeTarget []hooks.BeforeTarget

	// Activation hooks (for abilities/powers)
	Activatables []hooks.Activatable
	Reactions    []hooks.Reaction

	BeforeRoll []hooks.BeforeRoll
	ModifyRoll []hooks.ModifyRoll
	AfterRoll  []hooks.AfterRoll

	ModifyAC []hooks.ModifyAC

	Dispel []hooks.Dispel

	Saveable []types.Saveable

	Concentrating hooks.ConcentrationCheck
}

// Add adds a feature to the set
func (m *manager) Add(f Feature) {
	m.all = append(m.all, f)
	m.Rebuild()
}

// Remove removes a feature by its instance ID
func (m *manager) Remove(id types.FeatureInstanceID) bool {
	for i, f := range m.all {
		if f.ID() == id {
			m.all = append(m.all[:i], m.all[i+1:]...)
			m.Rebuild()
			return true
		}
	}
	return false
}

// Rebuild re-indexes all hook slices (call after bulk modifications)
func (m *manager) Rebuild() {
	// Clear existing caches
	m.BeforeAction = m.BeforeAction[:0]
	m.AfterAction = m.AfterAction[:0]
	m.BeforeAttack = m.BeforeAttack[:0]
	m.OnHit = m.OnHit[:0]
	m.ModifyAttackingDamage = m.ModifyAttackingDamage[:0]
	m.ModifyIncomingDamage = m.ModifyIncomingDamage[:0]
	m.BeforeDamage = m.BeforeDamage[:0]
	m.AfterDamage = m.AfterDamage[:0]
	m.OnTurnStart = m.OnTurnStart[:0]
	m.OnTurnEnd = m.OnTurnEnd[:0]
	m.ModifyTurnBudget = m.ModifyTurnBudget[:0]
	m.OnRest = m.OnRest[:0]
	m.BeforeTarget = m.BeforeTarget[:0]
	m.Activatables = m.Activatables[:0]
	m.Reactions = m.Reactions[:0]
	m.BeforeRoll = m.BeforeRoll[:0]
	m.ModifyRoll = m.ModifyRoll[:0]
	m.AfterRoll = m.AfterRoll[:0]
	m.ModifyAC = m.ModifyAC[:0]
	m.Dispel = m.Dispel[:0]
	m.Saveable = m.Saveable[:0]

	// Rebuild all indices via type assertions
	for _, f := range m.all {
		// Action hooks
		if h, ok := f.(hooks.BeforeAction); ok {
			m.BeforeAction = append(m.BeforeAction, h)
		}
		if h, ok := f.(hooks.AfterAction); ok {
			m.AfterAction = append(m.AfterAction, h)
		}

		// Combat hooks
		if h, ok := f.(hooks.BeforeAttack); ok {
			m.BeforeAttack = append(m.BeforeAttack, h)
		}
		if h, ok := f.(hooks.OnHit); ok {
			m.OnHit = append(m.OnHit, h)
		}
		if h, ok := f.(hooks.ModifyAttackingDamage); ok {
			m.ModifyAttackingDamage = append(m.ModifyAttackingDamage, h)
		}
		if h, ok := f.(hooks.ModifyIncomingDamage); ok {
			m.ModifyIncomingDamage = append(m.ModifyIncomingDamage, h)
		}
		if h, ok := f.(hooks.BeforeDamage); ok {
			m.BeforeDamage = append(m.BeforeDamage, h)
		}
		if h, ok := f.(hooks.AfterDamage); ok {
			m.AfterDamage = append(m.AfterDamage, h)
		}

		// Turn hooks
		if h, ok := f.(hooks.OnTurnStart); ok {
			m.OnTurnStart = append(m.OnTurnStart, h)
		}
		if h, ok := f.(hooks.OnTurnEnd); ok {
			m.OnTurnEnd = append(m.OnTurnEnd, h)
		}
		if h, ok := f.(hooks.ModifyTurnBudget); ok {
			m.ModifyTurnBudget = append(m.ModifyTurnBudget, h)
		}
		if h, ok := f.(hooks.OnRest); ok {
			m.OnRest = append(m.OnRest, h)
		}

		// Targeting hooks
		if h, ok := f.(hooks.BeforeTarget); ok {
			m.BeforeTarget = append(m.BeforeTarget, h)
		}

		// Activation hooks
		if h, ok := f.(hooks.Activatable); ok {
			m.Activatables = append(m.Activatables, h)
		}
		// Reaction hooks
		if h, ok := f.(hooks.Reaction); ok {
			m.Reactions = append(m.Reactions, h)
		}

		// Roll hooks
		if h, ok := f.(hooks.BeforeRoll); ok {
			m.BeforeRoll = append(m.BeforeRoll, h)
		}
		if h, ok := f.(hooks.ModifyRoll); ok {
			m.ModifyRoll = append(m.ModifyRoll, h)
		}
		if h, ok := f.(hooks.AfterRoll); ok {
			m.AfterRoll = append(m.AfterRoll, h)
		}

		if h, ok := f.(hooks.ModifyAC); ok {
			m.ModifyAC = append(m.ModifyAC, h)
		}

		if h, ok := f.(hooks.Dispel); ok {
			m.Dispel = append(m.Dispel, h)
		}

		if h, ok := f.(types.Saveable); ok {
			m.Saveable = append(m.Saveable, h)
		}

		if h, ok := f.(hooks.ConcentrationCheck); ok {
			m.Concentrating = h
		}
	}
}

// Has checks if a feature with the given instance ID exists
func (m *manager) Has(id types.FeatureInstanceID) bool {
	for _, f := range m.all {
		if f.ID() == id {
			return true
		}
	}
	return false
}

func (m *manager) HasType(key types.FeatureKey) bool {
	for _, f := range m.all {
		if f.Type() == key {
			return true
		}
	}
	return false
}

// Get returns the feature with the given instance ID, or nil and false if not found.
func (m *manager) Get(id types.FeatureInstanceID) (Feature, bool) {
	for _, f := range m.all {
		if f.ID() == id {
			return f, true
		}
	}
	return nil, false
}
func (m *manager) All() []Feature {
	return m.all
}

func (m *manager) BeforeActionHooks() []hooks.BeforeAction { return m.BeforeAction }
func (m *manager) AfterActionHooks() []hooks.AfterAction   { return m.AfterAction }

func (m *manager) BeforeAttackHooks() []hooks.BeforeAttack { return m.BeforeAttack }
func (m *manager) OnHitHooks() []hooks.OnHit               { return m.OnHit }
func (m *manager) ModifyAttackingDamageHooks() []hooks.ModifyAttackingDamage {
	return m.ModifyAttackingDamage
}
func (m *manager) ModifyIncomingDamageHooks() []hooks.ModifyIncomingDamage {
	return m.ModifyIncomingDamage
}
func (m *manager) BeforeDamageHooks() []hooks.BeforeDamage { return m.BeforeDamage }
func (m *manager) AfterDamageHooks() []hooks.AfterDamage   { return m.AfterDamage }

func (m *manager) OnTurnStartHooks() []hooks.OnTurnStart           { return m.OnTurnStart }
func (m *manager) OnTurnEndHooks() []hooks.OnTurnEnd               { return m.OnTurnEnd }
func (m *manager) ModifyTurnBudgetHooks() []hooks.ModifyTurnBudget { return m.ModifyTurnBudget }
func (m *manager) OnRestHooks() []hooks.OnRest                     { return m.OnRest }

func (m *manager) BeforeTargetHooks() []hooks.BeforeTarget { return m.BeforeTarget }

func (m *manager) ActivatablesHooks() []hooks.Activatable { return m.Activatables }
func (m *manager) ReactionHooks() []hooks.Reaction        { return m.Reactions }

func (m *manager) BeforeRollHooks() []hooks.BeforeRoll { return m.BeforeRoll }
func (m *manager) ModifyRollHooks() []hooks.ModifyRoll { return m.ModifyRoll }
func (m *manager) AfterRollHooks() []hooks.AfterRoll   { return m.AfterRoll }

func (m *manager) ModifyACHooks() []hooks.ModifyAC { return m.ModifyAC }

func (m *manager) DispelHooks() []hooks.Dispel { return m.Dispel }

func (m *manager) Saveables() []types.Saveable { return m.Saveable }

func (m *manager) ConcentrationHook() hooks.ConcentrationCheck { return m.Concentrating }
