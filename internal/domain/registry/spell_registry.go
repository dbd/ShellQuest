package registry

import (
	"fmt"
	"sort"

	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell/cantrip"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell/levelOne"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type SpellRegistry struct {
	byKey map[types.SpellKey]spell.SpellSpec
}

func NewSpellRegistry() *SpellRegistry {
	return &SpellRegistry{
		byKey: map[types.SpellKey]spell.SpellSpec{},
	}
}

func (r *SpellRegistry) Register(spec spell.SpellSpec) error {
	if spec.Key == "" {
		return fmt.Errorf("spell spec missing key")
	}
	if _, exists := r.byKey[spec.Key]; exists {
		return fmt.Errorf("spell spec already registered: %s", spec.Key)
	}
	r.byKey[spec.Key] = spec
	return nil
}

func (r *SpellRegistry) MustRegister(spec spell.SpellSpec) {
	if err := r.Register(spec); err != nil {
		panic(err)
	}
}

func (r *SpellRegistry) Get(key types.SpellKey) (spell.SpellSpec, bool) {
	spec, ok := r.byKey[key]
	return spec, ok
}

// All returns all registered spell specs sorted by name.
func (r *SpellRegistry) All() []spell.SpellSpec {
	specs := make([]spell.SpellSpec, 0, len(r.byKey))
	for _, s := range r.byKey {
		specs = append(specs, s)
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs
}

func (r *SpellRegistry) RegisterAll() {
	r.MustRegister(cantrip.FireBolt())
	r.MustRegister(levelOne.MagicMissile())
	r.MustRegister(levelOne.Thunderwave())
	r.MustRegister(levelOne.BurningHands())
	r.MustRegister(levelOne.Shield())
}
