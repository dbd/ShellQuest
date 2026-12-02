package fixtures

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateDagger() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponDagger,
		Category: types.ItemWeapon,
		BaseName: "Dagger",
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D4},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 20, // Thrown range
			RangeLong:   60, // Long range with disadvantage
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackMelee:          true,
				types.WeaponFinesse:        true,
				types.WeaponLight:          true,
				types.AttackThrown:         true,
			},
		},
	}
}
