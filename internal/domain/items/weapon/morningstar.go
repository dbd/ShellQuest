package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateMorningstar() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponMorningstar,
		BaseName: "Morningstar",
		Weight:   4,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamagePiercing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.WeaponMasterySap:      true,
			},
		},
	}
}
