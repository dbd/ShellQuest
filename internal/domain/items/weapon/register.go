package weapon

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// RegisterAll registers all class feature factories
func RegisterWeapons(r *items.Registry) error {
	// CunningDisengage
	if err := r.RegisterFactory(types.ItemKeyWeaponDagger, func(params map[string]any, ctx items.Ctx) (types.Item, error) {
		t := TemplateDagger()
		i, err := items.NewWeapon(*t)
		if err != nil {
			return nil, err
		}
		bp := i.ToParams()
		types.ApplyParams(bp, params)
		return i, nil
	}); err != nil {
		return fmt.Errorf("failed to register Rage factory: %w", err)
	}

	return nil
}
