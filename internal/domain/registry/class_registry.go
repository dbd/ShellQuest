package registry

import (
	"fmt"
	"sort"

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

// All returns all registered class specs sorted by name.
func (r *ClassRegistry) All() []class.ClassSpec {
	specs := make([]class.ClassSpec, 0, len(r.byKey))
	for _, s := range r.byKey {
		specs = append(specs, s)
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs
}

func (r *ClassRegistry) RegisterAll() {
	r.MustRegister(class.Barbarian())
	r.MustRegister(class.Wizard())
	r.MustRegister(class.Fighter())
}
