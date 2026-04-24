package effects

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spec struct {
	key     types.FeatureKey
	name    string
	feature func() (feature.Feature, types.Saveable)
}

// RegisterAll registers all class feature factories
func RegisterAll(r *feature.Registry) error {
	specs := []spec{
		{
			key:  types.FeatureRaging,
			name: "Raging",
			feature: func() (feature.Feature, types.Saveable) {
				f := &Raging{}
				return f, f
			},
		},
		{
			key:  types.FeatureRecklessAttacking,
			name: "Reckless Attack",
			feature: func() (feature.Feature, types.Saveable) {
				f := &RecklessAttacking{}
				return f, f
			},
		},
		{
			key:  types.FeatureConcentrating,
			name: "Concentrating",
			feature: func() (feature.Feature, types.Saveable) {
				f := &Concentrating{}
				return f, f
			},
		},
	}

	for _, spec := range specs {
		if err := r.RegisterFactory(spec.key, func(params map[string]any, ctx feature.Ctx) (feature.Feature, error) {
			f, sc := spec.feature()
			bp := sc.ToParams()
			types.ApplyParams(bp, params)
			return f, nil
		}); err != nil {
			return fmt.Errorf("failed to register %s factory: %w", spec.name, err)
		}

	}

	return nil
}
