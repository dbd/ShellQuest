package registry

import "github.com/dbd/ShellQuest/internal/domain/items"

type Registry struct {
	Classes     *ClassRegistry
	Spells      *SpellRegistry
	Species     *SpeciesRegistry
	Backgrounds *BackgroundRegistry
	Items       *items.Registry
}

// NewEmpty returns a registry set with nothing registered
func NewEmpty() *Registry {
	return &Registry{
		Classes:     NewClassRegistry(),
		Spells:      NewSpellRegistry(),
		Species:     NewSpeciesRegistry(),
		Backgrounds: NewBackgroundRegistry(),
		Items:       items.NewRegistry(),
	}
}

func New() *Registry {
	reg := NewEmpty()

	reg.Classes.RegisterAll()
	reg.Spells.RegisterAll()
	reg.Species.RegisterAll()
	reg.Backgrounds.RegisterAll()

	return reg
}

// GlobalRegistry is the set the engine reads. It is nil until a command or a
// test fixture assigns it.
var GlobalRegistry *Registry
