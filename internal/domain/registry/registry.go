package registry

type Registry struct {
	Classes *ClassRegistry
	Spells  *SpellRegistry
	// Items  *ItemRegistry
	// ...
}

func New() *Registry {
	reg := &Registry{
		Classes: NewClassRegistry(),
		Spells:  NewSpellRegistry(),
	}

	// Register built-in classes
	reg.Classes.RegisterAll()
	reg.Spells.RegisterAll()

	return reg
}

var GlobalRegistry *Registry

func init() {
	GlobalRegistry = New()
}
