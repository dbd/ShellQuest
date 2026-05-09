package feature

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Registry holds all registered feature types
type Registry struct {
	byFactory map[types.FeatureKey]Factory
}

// GrantSpec describes a feature to be granted without instantiating it
// Used by species, classes, and items to specify what features they grant
type GrantSpec struct {
	Type   types.FeatureKey
	Params map[string]any // Configuration parameters for the feature
	Unique bool           // If true, only one instance of this type per actor
}

// Ctx provides context for feature instantiation
type Ctx struct {
	OwnerID types.ActorID
	// Future: class keys, species keys, seed, etc.
}

// Factory creates a feature instance from parameters and context
type Factory func(params map[string]any, ctx Ctx) (Feature, error)

// NewRegistry creates a new feature registry
func NewRegistry() *Registry {
	return &Registry{
		byFactory: make(map[types.FeatureKey]Factory),
	}
}

// RegisterFactory registers a parameterized factory
func (r *Registry) RegisterFactory(t types.FeatureKey, f Factory) error {
	if t == types.FeatureUnknown {
		return fmt.Errorf("cannot register TypeUnknown")
	}

	if _, exists := r.byFactory[t]; exists {
		return fmt.Errorf("feature factory %v already registered", t)
	}

	r.byFactory[t] = f
	return nil
}

// NewWithParams creates a feature instance using parameterized factory
func (r *Registry) NewWithParams(t types.FeatureKey, params map[string]any, ctx Ctx) (Feature, error) {
	factory, ok := r.byFactory[t]
	if !ok {
		return nil, fmt.Errorf("unknown feature type: %v", t)
	}
	if params == nil {
		params = make(map[string]any)
	}
	params["actorID"] = ctx.OwnerID

	return factory(params, ctx)
}
