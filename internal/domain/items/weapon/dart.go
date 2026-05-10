package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateDart() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponDart,
		BaseName: "Dart",
		Weight:   0,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D4},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 20,
			RangeLong:   60,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackThrown:         true,
				types.WeaponFinesse:        true,
				types.WeaponMasteryVex:     true,
			},
		},
	}
}
