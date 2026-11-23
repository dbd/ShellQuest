package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spec struct {
	key     types.FeatureKey
	name    string
	newFunc func(ctx feature.Ctx) feature.SaveableFeature
}

// RegisterAll registers all class feature factories
func RegisterAll(r *feature.Registry) error {
	// CunningDisengage
	specs := []spec{
		{key: types.FeatureRage, name: "Rage", newFunc: NewRage},
		{key: types.FeatureRecklessAttack, name: "Reckless Attack", newFunc: NewRecklessAttack},
		{key: types.FeatureSecondWind, name: "Second Wind", newFunc: NewSecondWind},
		{key: types.FeatureTacticalMind, name: "Tactical Mind", newFunc: NewTacticalMind},
		{key: types.FeatureActionSurge, name: "Action Surge", newFunc: NewActionSurge},
	}
	for _, spec := range specs {
		if err := r.RegisterFactory(spec.key, func(params map[string]any, ctx feature.Ctx) (feature.Feature, error) {
			f := spec.newFunc(ctx)
			types.ApplyParams(f.ToParams(), params)
			return f, nil
		}); err != nil {
			return fmt.Errorf("failed to register %s factory: %w", spec.name, err)
		}

	}

	// Stateless features have no params to apply.
	if err := r.RegisterFactory(types.FeatureUnarmoredDefense, func(_ map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		return NewUnarmoredDefense(ctx), nil
	}); err != nil {
		return fmt.Errorf("failed to register Unarmored Defense factory: %w", err)
	}

	return nil
}
