package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateHalberd() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponHalberd,
		BaseName: "Halberd",
		Weight:   6,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D10},
			DamageType: types.DamageSlashing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.ItemWeapon:          struct{}{},
				types.AttackMelee:         struct{}{},
				types.WeaponHeavy:         struct{}{},
				types.WeaponTwoHanded:     struct{}{},
				types.WeaponMasteryCleave: struct{}{},
			},
		},
	}
}
