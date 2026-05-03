package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateSling() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponSling,
		BaseName: "Sling",
		Weight:   0,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D4},
			DamageType:  types.DamageBludgeoning,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 30,
			RangeLong:   120,
			Tags: types.Tags{
				types.ItemWeapon:        struct{}{},
				types.AttackRanged:      struct{}{},
				types.WeaponMasterySlow: struct{}{},
			},
		},
	}
}
