package registry

import (
	"fmt"
	"sort"

	"github.com/dbd/ShellQuest/internal/domain/specs/species"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type SpeciesRegistry struct {
	byKey map[types.SpeciesKey]species.SpeciesSpec
}

func NewSpeciesRegistry() *SpeciesRegistry {
	return &SpeciesRegistry{
		byKey: map[types.SpeciesKey]species.SpeciesSpec{},
	}
}

func (r *SpeciesRegistry) Register(spec species.SpeciesSpec) error {
	if spec.Key == "" {
		return fmt.Errorf("species spec missing key")
	}
	if _, exists := r.byKey[spec.Key]; exists {
		return fmt.Errorf("species spec already registered: %s", spec.Key)
	}
	r.byKey[spec.Key] = spec
	return nil
}

func (r *SpeciesRegistry) MustRegister(spec species.SpeciesSpec) {
	if err := r.Register(spec); err != nil {
		panic(err)
	}
}

func (r *SpeciesRegistry) Get(key types.SpeciesKey) (species.SpeciesSpec, bool) {
	spec, ok := r.byKey[key]
	return spec, ok
}

func (r *SpeciesRegistry) All() []species.SpeciesSpec {
	specs := make([]species.SpeciesSpec, 0, len(r.byKey))
	for _, s := range r.byKey {
		specs = append(specs, s)
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs
}

func (r *SpeciesRegistry) RegisterAll() {
	r.MustRegister(species.Human())
	r.MustRegister(species.ElfHigh())
}
