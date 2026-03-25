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
		c := Rage{}
		bp := c.ToParams()
		for key, param := range bp {
			if key == "id" {
				if _, ok := params[key]; !ok {
					param.Set(id)
					continue
				}
			}
			switch param.Hint {
			case types.HintString:
				if params == nil {
					param.Set(param.Default.(string))
					continue
				}
				if v, err := utils.String(params, key, param.Default.(string)); err == nil {
					param.Set(v)
				}
			case types.HintInt:
				if params == nil {
					param.Set(param.Default.(int))
					continue
				}
				if v, err := utils.Int(params, key, param.Default.(int)); err == nil {
					param.Set(v)
				}
			}

		}
		return &c, nil
	}); err != nil {
		return fmt.Errorf("failed to register Rage factory: %w", err)
	}

	return nil
}
