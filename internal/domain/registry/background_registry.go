package registry

import (
	"fmt"
	"sort"

	"github.com/dbd/ShellQuest/internal/domain/specs/background"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type BackgroundRegistry struct {
	byKey map[types.BackgroundKey]background.BackgroundSpec
}

func NewBackgroundRegistry() *BackgroundRegistry {
	return &BackgroundRegistry{
		byKey: map[types.BackgroundKey]background.BackgroundSpec{},
	}
}

func (r *BackgroundRegistry) Register(spec background.BackgroundSpec) error {
	if spec.Key == "" {
		return fmt.Errorf("background spec missing key")
	}
	if _, exists := r.byKey[spec.Key]; exists {
		return fmt.Errorf("background spec already registered: %s", spec.Key)
	}
	r.byKey[spec.Key] = spec
	return nil
}

func (r *BackgroundRegistry) MustRegister(spec background.BackgroundSpec) {
	if err := r.Register(spec); err != nil {
		panic(err)
	}
}

func (r *BackgroundRegistry) Get(key types.BackgroundKey) (background.BackgroundSpec, bool) {
	spec, ok := r.byKey[key]
	return spec, ok
}

func (r *BackgroundRegistry) All() []background.BackgroundSpec {
	specs := make([]background.BackgroundSpec, 0, len(r.byKey))
	for _, s := range r.byKey {
		specs = append(specs, s)
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs
}

func (r *BackgroundRegistry) RegisterAll() {
	r.MustRegister(background.Acolyte())
	r.MustRegister(background.Criminal())
	r.MustRegister(background.Sage())
	r.MustRegister(background.Soldier())
}
