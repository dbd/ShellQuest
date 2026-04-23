package effect

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// manager manages temporary effects on an actor
type Manager interface {
	Add(effect *types.Effect) error
	RemoveByIndex(index int)
	Remove(effectType types.EffectType) int
	RemoveByFeatureSource(source types.FeatureInstanceID) int
	RemoveByActorSource(source types.ActorID) int
	Has(effectType types.EffectType) bool
	HasAny(effectType []types.EffectType) bool
	Get(effectType types.EffectType) *types.Effect
	GetAll(effectType types.EffectType) []*types.Effect
	GetByCastInstanceID(id types.CastInstanceID) []*types.Effect
	All() []*types.Effect
	Count() int
	Tick() []types.Effect
	IsConcentrating() bool
	Extend(effectType types.EffectType, additionalDuration int) int
}

// manager holds temporary effects on an actor
type manager struct {
	effects []*types.Effect
}

func NewManager() *manager {
	return &manager{}
}

// Add adds an effect to the manager. If the effect requires concentration,
// any existing concentration effects are removed first.
func (m *manager) Add(effect *types.Effect) error {
	if effect.Type == types.EffectConcentrating && m.IsConcentrating() {
		return fmt.Errorf("can't add another concentration effect, must be removed first")
	}

	m.effects = append(m.effects, effect)
	return nil
}

// Remove removes an effect by index
func (m *manager) RemoveByIndex(index int) {
	if index >= 0 && index < len(m.effects) {
		m.effects = append(m.effects[:index], m.effects[index+1:]...)
	}
}

// RemoveByType removes all effects of a specific type
func (m *manager) Remove(effectType types.EffectType) int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].Type == effectType {
			m.RemoveByIndex(i)
			removed++
		}
	}
	return removed
}

// RemoveByFeatureSource removes all effects from a specific feature source
func (m *manager) RemoveByFeatureSource(source types.FeatureInstanceID) int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].FeatureSourceID == source {
			m.RemoveByIndex(i)
			removed++
		}
	}
	return removed
}

// RemoveByActorSource removes all effects from a specific actor source
func (m *manager) RemoveByActorSource(source types.ActorID) int {
	removed := 0
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].ActorSourceID == source {
			m.RemoveByIndex(i)
			removed++
		}
	}
	return removed
}

// Has checks if the actor has an effect of the given type
func (m *manager) Has(effectType types.EffectType) bool {
	for _, e := range m.effects {
		if e.Type == effectType {
			return true
		}
	}
	return false
}

// Has checks if the actor has an effect of the given type
func (m *manager) HasAny(effs []types.EffectType) bool {
	return slices.ContainsFunc(effs, func(e types.EffectType) bool {
		return m.Has(e)
	})
}

// Get returns the first effect of the given type (nil if not found)
func (m *manager) Get(effectType types.EffectType) *types.Effect {
	for _, e := range m.effects {
		if e.Type == effectType {
			return e
		}
	}
	return nil
}

// GetAll returns all effects of the given type
func (m *manager) GetAll(effectType types.EffectType) []*types.Effect {
	var result []*types.Effect
	for _, e := range m.effects {
		if e.Type == effectType {
			result = append(result, e)
		}
	}
	return result
}

func (m *manager) GetByCastInstanceID(id types.CastInstanceID) []*types.Effect {
	res := []*types.Effect{}
	for _, e := range m.effects {
		if e.CastInstanceID == id {
			res = append(res, e)
		}
	}
	return res
}

// All returns all effects
func (m *manager) All() []*types.Effect {
	return m.effects
}

// Count returns the total number of effects
func (m *manager) Count() int {
	return len(m.effects)
}

// Tick decrements all effect durations and returns
// copies of every effect that expired. Callers use the returned values to
// produce the appropriate events (ExpireEffect, RemoveFeature, etc.).
func (m *manager) Tick() []types.Effect {
	var expired []types.Effect
	for i := len(m.effects) - 1; i >= 0; i-- {
		if m.effects[i].Tick() {
			expired = append(expired, *m.effects[i])
		}
	}
	return expired
}

// IsConcentrating returns true if the actor has any concentration effect
func (m *manager) IsConcentrating() bool {
	return slices.ContainsFunc(m.effects, func(e *types.Effect) bool {
		return e.Type == types.EffectConcentrating
	})
}

// Extend extends the duration of effects of a given type
func (m *manager) Extend(effectType types.EffectType, additionalDuration int) int {
	extended := 0
	for _, e := range m.effects {
		if e.Type == effectType {
			e.Ticks += types.Tick(additionalDuration)
			extended++
		}
	}
	return extended
}
