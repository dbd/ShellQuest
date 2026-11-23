package species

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

// RegisterAll registers all species feature factories
func RegisterAll(r *feature.Registry) error {
	specs := []spec{
		{
			key:     types.FeatureLucky,
			name:    "Lucky",
			newFunc: func() feature.Feature { return &Lucky{} },
		},
		{
			key:     types.FeatureFeyAncestry,
			name:    "Fey Ancestry",
			newFunc: func() feature.Feature { return &FeyAncestry{} },
		},
		{
			key:     types.FeatureResourceful,
			name:    "Resourceful",
			newFunc: func() feature.Feature { return &Resourceful{} },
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
