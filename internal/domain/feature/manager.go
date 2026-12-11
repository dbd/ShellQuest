package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func NewManager() *manager {
	return &manager{all: []Feature{}}
}

// Manager owns an actor's features in insertion order. Hooks are discovered by type
// at the dispatch site with hooks.Of; the manager keeps no hook index.
type Manager interface {
	Add(f Feature)
	Remove(id types.FeatureInstanceID) bool
	Has(id types.FeatureInstanceID) bool
	HasType(key types.FeatureKey) bool
	Get(id types.FeatureInstanceID) (Feature, bool)
	GetType(key types.FeatureKey) (Feature, bool)
	All() []Feature
}

type manager struct {
	all []Feature
}

// Add adds a feature to the set
func (m *manager) Add(f Feature) {
	m.all = append(m.all, f)
}

// Remove removes a feature by its instance ID
func (m *manager) Remove(id types.FeatureInstanceID) bool {
	for i, f := range m.all {
		if f.ID() == id {
			m.all = append(m.all[:i], m.all[i+1:]...)
			return true
		}
	}
	return false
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

// GetType returns the first feature with the given key, or nil and false if not found.
func (m *manager) GetType(key types.FeatureKey) (Feature, bool) {
	for _, f := range m.all {
		if f.Type() == key {
			return f, true
		}
	}
	return nil, false
}

func (m *manager) All() []Feature {
	return m.all
}
