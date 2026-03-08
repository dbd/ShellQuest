package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// RegisterAll registers all class feature factories
func RegisterAll(r *feature.Registry) error {
	// CunningDisengage
	if err := r.RegisterFactory(types.FeatureRage, func(id types.FeatureInstanceID, params map[string]any, ctx feature.Ctx) (feature.Feature, error) {
		class := types.ClassBarbarian
		if c, err := utils.String(params, "class", string(types.ClassBarbarian)); err == nil {
			class = types.ClassKeyFromString(c)
		}
		c := NewRage(id, class)

		// Restore state (factory is in same package, can access private fields)
		if used, err := utils.Int(params, "used", 0); err == nil {
			c.used = used
		}
		// Restore state (factory is in same package, can access private fields)
		if uses, err := utils.Int(params, "uses", 2); err == nil {
			c.used = uses
		}

		return c, nil
	}); err != nil {
		return fmt.Errorf("failed to register Rage factory: %w", err)
	}

	return nil
}
