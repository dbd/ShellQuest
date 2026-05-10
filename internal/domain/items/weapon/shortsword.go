package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateShortsword() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponShortsword,
		BaseName: "Shortsword",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D6},
			DamageType: types.DamagePiercing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.WeaponFinesse:         true,
				types.WeaponLight:           true,
				types.WeaponMasteryVex:      true,
			},
		},
	}
}
