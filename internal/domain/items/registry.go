package items

import (
	"fmt"
	"maps"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Registry holds all item templates
type Registry struct {
	byFactory  map[types.ItemKey]Factory
	categories map[types.ItemKey]types.ItemCategory
}

type Ctx struct {
	OwnerID types.ActorID
}

type Factory func(params map[string]any, ctx Ctx) (types.Item, error)

// NewRegistry creates a new item registry
func NewRegistry() *Registry {
	return &Registry{
		byFactory:  make(map[types.ItemKey]Factory),
		categories: make(map[types.ItemKey]types.ItemCategory),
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

// RegisterTemplate registers a factory under tmpl.Key that builds a weapon,
// armor or plain item depending on which spec the template carries. Each item
// gets its own copy of the template, and saved params are applied over it.
func (r *Registry) RegisterTemplate(tmpl types.ItemTemplate) error {
	if tmpl.Weapon != nil && tmpl.Armor != nil {
		return fmt.Errorf("item template %v has both a weapon and an armor spec", tmpl.Key)
	}
	err := r.RegisterFactory(tmpl.Key, func(params map[string]any, _ Ctx) (types.Item, error) {
		i, err := newFromTemplate(cloneTemplate(tmpl))
		if err != nil {
			return nil, err
		}
		types.ApplyParams(i.ToParams(), params)
		return i, nil
	})
	if err != nil {
		return err
	}
	r.categories[tmpl.Key] = tmpl.Category
	return nil
}

// Has reports whether an item is registered under key
func (r *Registry) Has(key types.ItemKey) bool {
	_, ok := r.byFactory[key]
	return ok
}

// Category returns the category of the template registered under key
func (r *Registry) Category(key types.ItemKey) (types.ItemCategory, bool) {
	category, ok := r.categories[key]
	return category, ok
}

// Keys returns every registered item key, sorted
func (r *Registry) Keys() []types.ItemKey {
	return slices.Sorted(maps.Keys(r.byFactory))
}

func newFromTemplate(tmpl types.ItemTemplate) (types.Item, error) {
	switch {
	case tmpl.Weapon != nil:
		return NewWeapon(tmpl)
	case tmpl.Armor != nil:
		return NewArmor(tmpl)
	default:
		return NewItem(tmpl)
	}
}

// cloneTemplate copies the parts of a template that items would otherwise share
func cloneTemplate(tmpl types.ItemTemplate) types.ItemTemplate {
	if tmpl.Weapon != nil {
		w := *tmpl.Weapon
		w.Tags = maps.Clone(w.Tags)
		w.DamageDice = slices.Clone(w.DamageDice)
		tmpl.Weapon = &w
	}
	if tmpl.Armor != nil {
		a := *tmpl.Armor
		a.Tags = maps.Clone(a.Tags)
		tmpl.Armor = &a
	}
	return tmpl
}

func (r *Registry) NewWithParams(t types.ItemKey, params map[string]any, ctx Ctx) (types.Item, error) {
	factory, ok := r.byFactory[t]
	if !ok {
		return nil, fmt.Errorf("unknown item type: %v", t)
	}
	return factory(params, ctx)
}
