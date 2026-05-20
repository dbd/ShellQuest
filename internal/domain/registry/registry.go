package registry

type Registry struct {
	Classes     *ClassRegistry
	Spells      *SpellRegistry
	Species     *SpeciesRegistry
	Backgrounds *BackgroundRegistry
	// Items  *ItemRegistry
	// ...
}

func New() *Registry {
	reg := &Registry{
		Classes:     NewClassRegistry(),
		Spells:      NewSpellRegistry(),
		Species:     NewSpeciesRegistry(),
		Backgrounds: NewBackgroundRegistry(),
	}

	reg.Classes.RegisterAll()
	reg.Spells.RegisterAll()
	reg.Species.RegisterAll()
	reg.Backgrounds.RegisterAll()

	return reg
}

var GlobalRegistry *Registry

func init() {
	GlobalRegistry = New()
}
