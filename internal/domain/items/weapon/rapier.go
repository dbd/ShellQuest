package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateRapier() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponRapier,
		BaseName: "Rapier",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamagePiercing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.WeaponFinesse:         true,
				types.WeaponMasteryVex:      true,
			},
		},
	}
}
