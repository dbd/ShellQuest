package registry

type Registry struct {
	Classes *ClassRegistry
	// Spells *SpellRegistry
	// Items  *ItemRegistry
	// ...
}

func New() *Registry {
	reg := &Registry{
		Classes: NewClassRegistry(),
	}

	// Register built-in classes
	reg.Classes.RegisterAll()

	return reg
}
