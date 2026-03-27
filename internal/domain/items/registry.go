package items

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Registry holds all item templates
type Registry struct {
	byFactory map[types.ItemKey]Factory
}

type Ctx struct {
	OwnerID types.ActorID
}

type Factory func(id types.ItemInstanceID, params map[string]any, ctx Ctx) (types.Item, error)

// NewRegistry creates a new item registry
func NewRegistry() *Registry {
	return &Registry{
		byFactory: make(map[types.ItemKey]Factory),
	}
}

// RegisterFactory registers a parameterized factory
func (r *Registry) RegisterFactory(t types.ItemKey, f Factory) error {
	if t == types.ItemKeyInvalid {
		return fmt.Errorf("cannot register TypeUnknown")
	}

	if _, exists := r.byFactory[t]; exists {
		return fmt.Errorf("item factory %v already registered", t)
	}

	r.byFactory[t] = f
	return nil
}

func (r *Registry) NewWithParams(t types.ItemKey, id types.ItemInstanceID, params map[string]any, ctx Ctx) (types.Item, error) {
	factory, ok := r.byFactory[t]
	if !ok {
		return nil, fmt.Errorf("unknown item type: %v", t)
	}
	return factory(id, params, ctx)
}
