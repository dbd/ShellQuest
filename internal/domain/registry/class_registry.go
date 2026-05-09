package registry

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type ClassRegistry struct {
	byKey map[types.ClassKey]class.ClassSpec
}

func NewClassRegistry() *ClassRegistry {
	return &ClassRegistry{
		byKey: map[types.ClassKey]class.ClassSpec{},
	}
}

func (r *ClassRegistry) Register(spec class.ClassSpec) error {
	if spec.Key == "" {
		return fmt.Errorf("class spec missing key")
	}
	if _, exists := r.byKey[spec.Key]; exists {
		return fmt.Errorf("class spec already registered: %s", spec.Key)
	}
	r.byKey[spec.Key] = spec
	return nil
}

func (r *ClassRegistry) MustRegister(spec class.ClassSpec) {
	if err := r.Register(spec); err != nil {
		panic(err)
	}
}

func (r *ClassRegistry) Get(key types.ClassKey) (class.ClassSpec, bool) {
	spec, ok := r.byKey[key]
	return spec, ok
}

func (r *ClassRegistry) RegisterAll() {
	r.MustRegister(class.Barbarian())
	r.MustRegister(class.Wizard())
	r.MustRegister(class.Fighter())
}
