package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateHandCrossbow() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponHandCrossbow,
		BaseName: "Hand Crossbow",
		Weight:   3,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D6},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategoryMartial,
			RangeNormal: 30,
			RangeLong:   120,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackRanged:          true,
				types.WeaponLight:           true,
				types.WeaponMasteryVex:      true,
			},
		},
	}
}
