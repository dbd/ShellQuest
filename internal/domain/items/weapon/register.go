package weapon

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// RegisterAll registers all class feature factories
func RegisterWeapons(r *items.Registry) error {
	// CunningDisengage
	if err := r.RegisterFactory(types.ItemKeyWeaponDagger, func(id types.ItemInstanceID, params map[string]any, ctx items.Ctx) (types.Item, error) {
		t := TemplateDagger()
		i, err := items.NewItem(*t)
		if err != nil {
			return nil, err
		}
		bp := i.ToParams()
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
		return i, nil
	}); err != nil {
		return fmt.Errorf("failed to register Rage factory: %w", err)
	}

	return nil
}
