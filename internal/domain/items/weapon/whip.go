package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateWhip() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponWhip,
		BaseName: "Whip",
		Weight:   3,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D4},
			DamageType: types.DamageSlashing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.ItemWeapon:        struct{}{},
				types.AttackMelee:       struct{}{},
				types.WeaponFinesse:     struct{}{},
				types.WeaponMasterySlow: struct{}{},
			},
		},
	}
}
