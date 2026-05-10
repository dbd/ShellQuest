package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateScimitar() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponScimitar,
		BaseName: "Scimitar",
		Weight:   3,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D6},
			DamageType: types.DamageSlashing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.WeaponFinesse:         true,
				types.WeaponLight:           true,
				types.WeaponMasteryNick:     true,
			},
		},
	}
}
