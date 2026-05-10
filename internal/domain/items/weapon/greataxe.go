package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateGreataxe() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponGreataxe,
		BaseName: "Greataxe",
		Weight:   7,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D12},
			DamageType: types.DamageSlashing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.WeaponHeavy:           true,
				types.WeaponTwoHanded:       true,
				types.WeaponMasteryCleave:   true,
			},
		},
	}
}
