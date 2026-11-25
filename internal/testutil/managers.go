package testutil

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// MockFeatureManager holds features in insertion order without importing the
// feature package. Hooks are discovered with hooks.Of.
type MockFeatureManager struct {
	features []hooks.Feature
}

func (m *MockFeatureManager) Add(f hooks.Feature) {
	m.features = append(m.features, f)
}

// Hooks returns a fresh slice of the features, matching state.Actor.Hooks.
func (m *MockFeatureManager) Hooks() []hooks.Feature {
	return slices.Clone(m.features)
}

// MockEffectManager satisfies the subset of effect.Manager used in tests
// without importing the effect package.
type MockEffectManager struct {
	effects []*types.Effect
}

func (m *MockEffectManager) Add(e *types.Effect) error {
	m.effects = append(m.effects, e)
	return nil
}

// Has reports whether an effect of type t is present. A nil manager has none.
func (m *MockEffectManager) Has(t types.EffectType) bool {
	if m == nil {
		return false
	}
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
