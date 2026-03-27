package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// RegisterAll registers all class feature factories
func RegisterAll(r *feature.Registry) error {
	// CunningDisengage
	if err := r.RegisterFactory(types.FeatureRage, func(params map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		c := &Rage{}
		bp := c.ToParams()
		types.ApplyParams(bp, params)
		return c, nil
	}); err != nil {
		return fmt.Errorf("failed to register Rage factory: %w", err)
	}

	return nil
}
