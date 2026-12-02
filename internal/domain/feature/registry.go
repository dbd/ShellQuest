package feature

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Registry holds all registered feature types
type Registry struct {
	byFactory map[types.FeatureKey]Factory
}

// Has reports whether a factory is registered for key, without building a feature
func (r *Registry) Has(key types.FeatureKey) bool {
	_, ok := r.byFactory[key]
	return ok
}

// GrantSpec describes a feature to be granted without instantiating it
// Used by species, classes, and items to specify what features they grant
type GrantSpec struct {
	Type   types.FeatureKey
	Params map[string]any // Configuration parameters for the feature
	Unique bool           // If true, only one instance of this type per actor
}

// Ctx provides context for feature instantiation. Factories set owner and class
// from Ctx first, then apply params, so saved params win on load and Ctx supplies
// the values on a fresh grant. ClassKey is zero unless granted by a class. ID is
// the saved instance ID on restore and zero on a fresh grant.
type Ctx struct {
	OwnerID        types.ActorID
	ClassKey       types.ClassKey
	CastInstanceID types.CastInstanceID
	ID             types.FeatureInstanceID
}

// InstanceID returns ctx.ID if set, otherwise a newly allocated instance ID.
func (c Ctx) InstanceID() types.FeatureInstanceID {
	if c.ID != types.InvalidFeatureInstanceID {
		return c.ID
	}
	return types.NewFeatureInstanceID()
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
	return factory(params, ctx)
}
