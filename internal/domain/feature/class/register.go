package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spec struct {
	key     types.FeatureKey
	name    string
	base    any
	newFunc func() *feature.Feature
}

// RegisterAll registers all class feature factories
func RegisterAll(r *feature.Registry) error {
	// CunningDisengage
	specs := []spec{
		{
			key:  types.FeatureRage,
			name: "Rage",
			base: &Rage{},
		},
		{
			key:  types.FeatureRecklessAttack,
			name: "Reckless Attack",
			base: &RecklessAttack{},
		},
		{
			key:  types.FeatureUnarmoredDefense,
			name: "Unarmored Defense",
			base: &UnarmoredDefense{},
		},
		{
			key:  types.FeatureSecondWind,
			name: "Second Wind",
			base: &SecondWind{},
		},
		{
			key:  types.FeatureTacticalMind,
			name: "Tactical Mind",
			base: &TacticalMind{},
		},
		{
			key:  types.FeatureActionSurge,
			name: "Action Surge",
			base: &ActionSurge{},
		},
	}
	for _, spec := range specs {
		if err := r.RegisterFactory(spec.key, func(params map[string]any, ctx feature.Ctx) (feature.Feature, error) {
			f := spec.base.(feature.Feature)
			if s, ok := f.(types.Saveable); ok {
				bp := s.ToParams()
				types.ApplyParams(bp, params)
				s, _ := s.(feature.Feature)
				return s, nil
			}
			if spec.newFunc != nil {
				return *spec.newFunc(), nil
			}
			return nil, fmt.Errorf("don't know how to create factory for: %s", spec.name)
		}); err != nil {
			return fmt.Errorf("failed to register %s factory: %w", spec.name, err)
		}

	}

	return nil
}
