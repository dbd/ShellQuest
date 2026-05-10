package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateMaul() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponMaul,
		BaseName: "Maul",
		Weight:   10,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D6, dice.D6},
			DamageType: types.DamageBludgeoning,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.WeaponHeavy:           true,
				types.WeaponTwoHanded:       true,
				types.WeaponMasteryTopple:   true,
			},
		},
	}
}
