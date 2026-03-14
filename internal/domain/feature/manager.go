package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// FeatureSet holds features with pre-indexed hook slices for performance
type Manager struct {
	All []Feature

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

	// Targeting hooks
	BeforeTarget []hooks.BeforeTarget

	// Activation hooks (for abilities/powers)
	Activatables []hooks.Activatable

	// TODO: Add more as needed (OnRest, OnKill, etc.)
	BeforeRoll []hooks.BeforeRoll
	ModifyRoll []hooks.ModifyRoll
	AfterRoll  []hooks.AfterRoll
}

// Add adds a feature to the set
func (m *Manager) Add(f Feature) {
	m.All = append(m.All, f)
	m.Rebuild()
}

// Remove removes a feature by its instance ID
func (m *Manager) Remove(id types.FeatureInstanceID) bool {
	for i, f := range m.All {
		if f.ID() == id {
			m.All = append(m.All[:i], m.All[i+1:]...)
			m.Rebuild()
			return true
		}
	}
	return false
}

// Rebuild re-indexes all hook slices (call after bulk modifications)
func (m *Manager) Rebuild() {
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
	m.BeforeTarget = m.BeforeTarget[:0]
	m.Activatables = m.Activatables[:0]
	m.BeforeRoll = m.BeforeRoll[:0]
	m.ModifyRoll = m.ModifyRoll[:0]
	m.AfterRoll = m.AfterRoll[:0]

	// Rebuild all indices via type assertions
	for _, f := range m.All {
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

		// Targeting hooks
		if h, ok := f.(hooks.BeforeTarget); ok {
			m.BeforeTarget = append(m.BeforeTarget, h)
		}

		// Activation hooks
		if h, ok := f.(hooks.Activatable); ok {
			m.Activatables = append(m.Activatables, h)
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
	}
}

// Has checks if a feature with the given instance ID exists
func (m *Manager) Has(id types.FeatureInstanceID) bool {
	for _, f := range m.All {
		if f.ID() == id {
			return true
		}
	}
	return false
}

// Get returns the feature with the given instance ID, or nil and false if not found.
func (m *Manager) Get(id types.FeatureInstanceID) (Feature, bool) {
	for _, f := range m.All {
		if f.ID() == id {
			return f, true
		}
	}
	return nil, false
}
