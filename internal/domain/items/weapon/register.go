package weapon

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spec struct {
	key          types.ItemKey
	name         string
	templateFunc func() *types.ItemTemplate
}

// RegisterAll registers all class feature factories
func RegisterWeapons(r *items.Registry) error {
	// CunningDisengage
	specs := []spec{
		{
			key:          types.ItemKeyWeaponUnarmedStrike,
			name:         "Unarmed Strike",
			templateFunc: TemplateUnarmedStrike,
		},
		{
			key:          types.ItemKeyWeaponDagger,
			name:         "Dagger",
			templateFunc: TemplateDagger,
		},
	}
	for _, spec := range specs {
		if err := r.RegisterFactory(spec.key, func(params map[string]any, ctx items.Ctx) (types.Item, error) {
			t := spec.templateFunc()
			i, err := items.NewWeapon(*t)
			if err != nil {
				return nil, err
			}
			bp := i.ToParams()
			types.ApplyParams(bp, params)
			return i, nil
		}); err != nil {
			return fmt.Errorf("failed to register %s factory: %w", spec.name, err)
		}

	}

	return nil
}
