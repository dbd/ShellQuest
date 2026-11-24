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

type Factory func(params map[string]any, ctx Ctx) (types.Item, error)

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

// RegisterTemplate registers a factory for a plain item (no weapon or armor
// spec) under tmpl.Key. Saved params are applied over a fresh item.
func (r *Registry) RegisterTemplate(tmpl types.ItemTemplate) error {
	if tmpl.Weapon != nil || tmpl.Armor != nil {
		return fmt.Errorf("item template %v has a weapon or armor spec; register it with its own factory", tmpl.Key)
	}
	return r.RegisterFactory(tmpl.Key, func(params map[string]any, _ Ctx) (types.Item, error) {
		i, err := NewItem(tmpl)
		if err != nil {
			return nil, err
		}
		types.ApplyParams(i.ToParams(), params)
		return i, nil
	})
}

func (r *Registry) NewWithParams(t types.ItemKey, params map[string]any, ctx Ctx) (types.Item, error) {
	factory, ok := r.byFactory[t]
	if !ok {
		return nil, fmt.Errorf("unknown item type: %v", t)
	}
	return factory(params, ctx)
}
