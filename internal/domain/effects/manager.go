package effects

import "github.com/dbd/ShellQuest/internal/domain/types"

// Manager manages temporary effects on an actor
// Works with Effect structs only (no actor dependency)
type Manager struct {
	effects []*types.Effect
}

// Add adds an effect to the actor
func (m *Manager) Add(effect *types.Effect) error {
	// If concentration, remove existing concentration effects
	if effect.Concentration {
		m.RemoveConcentration()
	}

	m.effects = append(m.effects, effect)
	return nil
}

// Remove removes an effect by index
func (m *Manager) Remove(index int) {
	if index >= 0 && index < len(m.effects) {
		m.effects = append(m.effects[:index], m.effects[index+1:]...)
	}
}

// RemoveByType removes all effects of a specific type
func (m *Manager) RemoveByType(effectType types.EffectType) int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].Type == effectType {
			m.Remove(i)
			removed++
		}
	}
	return removed
}

// RemoveByFeatureSource removes all effects from a specific feature source
func (m *Manager) RemoveByFeatureSource(source types.FeatureInstanceID) int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].FeatureSourceID == source {
			m.Remove(i)
			removed++
		}
	}
	return removed
}

// RemoveByActorSource removes all effects from a specific actor source
func (m *Manager) RemoveByActorSource(source types.ActorID) int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].ActorSourceID == source {
			m.Remove(i)
			removed++
		}
	}
	return removed
}

// RemoveConcentration removes all concentration effects
func (m *Manager) RemoveConcentration() int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].Concentration {
			m.Remove(i)
			removed++
		}
	}
	return removed
}

// Has checks if the actor has an effect of the given type
func (m *Manager) Has(effectType types.EffectType) bool {
	for _, e := range m.effects {
		if e.Type == effectType {
			return true
		}
	}
	return false
}

// Get returns the first effect of the given type (nil if not found)
func (m *Manager) Get(effectType types.EffectType) *types.Effect {
	for _, e := range m.effects {
		if e.Type == effectType {
			return e
		}
	}
	return nil
}

// GetAll returns all effects of the given type
func (m *Manager) GetAll(effectType types.EffectType) []*types.Effect {
	var result []*types.Effect
	for _, e := range m.effects {
		if e.Type == effectType {
			result = append(result, e)
		}
	}
	return result
}

// All returns all effects
func (m *Manager) All() []*types.Effect {
	return m.effects
}

// Count returns the total number of effects
func (m *Manager) Count() int {
	return len(m.effects)
}

// Tick decrements all effect durations and removes expired effects
// Returns FeatureInstanceIDs of expired effects for cleanup
func (m *Manager) Tick() []types.FeatureInstanceID {
	var expiredFeatureIDs []types.FeatureInstanceID

	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].Tick() {
			// Collect feature ID before removing
			if m.effects[i].FeatureSourceID != types.InvalidFeatureInstanceID {
				expiredFeatureIDs = append(expiredFeatureIDs, m.effects[i].FeatureSourceID)
			}
			m.Remove(i)
		}
	}

	return expiredFeatureIDs
}

// IsConcentrating returns true if the actor has any concentration effect
func (m *Manager) IsConcentrating() bool {
	for _, e := range m.effects {
		if e.Concentration {
			return true
		}
	}
	return false
}

// Extend extends the duration of effects of a given type
func (m *Manager) Extend(effectType types.EffectType, additionalDuration int) int {
	extended := 0
	for _, e := range m.effects {
		if e.Type == effectType {
			e.Ticks += types.Tick(additionalDuration)
			extended++
		}
	}
	return extended
}
