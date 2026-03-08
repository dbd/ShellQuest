package effects

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// RegisterAll registers all class feature factories
func RegisterAll(r *feature.Registry) error {
	// CunningDisengage
	if err := r.RegisterFactory(types.FeatureRaging, func(id types.FeatureInstanceID, params map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		class := types.ClassBarbarian
		if c, err := utils.String(params, "class", string(types.ClassBarbarian)); err == nil {
			class = types.ClassKeyFromString(c)
		}
		c := NewRaging(id, class)

		// Restore state (factory is in same package, can access private fields)
		if attacked, err := utils.Bool(params, "target", false); err == nil {
			c.attacked = attacked
		}
		if targeted, err := utils.Bool(params, "target", false); err == nil {
			c.targeted = targeted
		}

		return c, nil
	}); err != nil {
		return fmt.Errorf("failed to register Raging factory: %w", err)
	}

	return nil
}
