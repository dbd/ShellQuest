package items

import (
	"github.com/dbd/ShellQuest/internal/domain/items/weapon"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Registry holds all item templates
type Registry struct {
	templates map[types.ItemKey]*types.ItemTemplate
}

// NewRegistry creates a new item registry
func NewRegistry() *Registry {
	return &Registry{
		templates: make(map[types.ItemKey]*types.ItemTemplate),
	}
}

// Register adds a template to the registry
func (r *Registry) Register(t *types.ItemTemplate) {
	r.templates[t.Key] = t
}

// Get retrieves a template by key
func (r *Registry) Get(key types.ItemKey) *types.ItemTemplate {
	return r.templates[key]
}

// RegisterDefaultItems adds common weapons and items
func RegisterDefaultItems(r *Registry) {
	// Simple weapons
	r.Register(weapon.TemplateDagger())
	// r.Register(weapon.TemplateShortSword())

	// // Martial weapons
	// r.Register(weapon.TemplateLongSword())
	// r.Register(weapon.TemplateGreatsword())
}
