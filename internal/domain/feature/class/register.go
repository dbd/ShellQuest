package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spec struct {
	key     types.FeatureKey
	name    string
	newFunc func() feature.Feature
}

// RegisterAll registers all class feature factories
func RegisterAll(r *feature.Registry) error {
	// CunningDisengage
	specs := []spec{
		{
			key:     types.FeatureRage,
			name:    "Rage",
			newFunc: func() feature.Feature { return &Rage{} },
		},
		{
			key:     types.FeatureRecklessAttack,
			name:    "Reckless Attack",
			newFunc: func() feature.Feature { return &RecklessAttack{} },
		},
		{
			key:     types.FeatureUnarmoredDefense,
			name:    "Unarmored Defense",
			newFunc: func() feature.Feature { return &UnarmoredDefense{id: types.NewFeatureInstanceID()} },
		},
		{
			key:     types.FeatureSecondWind,
			name:    "Second Wind",
			newFunc: func() feature.Feature { return &SecondWind{} },
		},
		{
			key:     types.FeatureTacticalMind,
			name:    "Tactical Mind",
			newFunc: func() feature.Feature { return &TacticalMind{} },
		},
		{
			key:     types.FeatureActionSurge,
			name:    "Action Surge",
			newFunc: func() feature.Feature { return &ActionSurge{} },
		},
	}
	for _, spec := range specs {
		if err := r.RegisterFactory(spec.key, func(params map[string]any, ctx feature.Ctx) (feature.Feature, error) {
			f := spec.newFunc()
			if s, ok := f.(types.Saveable); ok {
				types.ApplyParams(s.ToParams(), params)
			}
			return f, nil
		}); err != nil {
			return fmt.Errorf("failed to register %s factory: %w", spec.name, err)
		}

	}

	return nil
}
