package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateWarhammer() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponWarhammer,
		BaseName: "Warhammer",
		Weight:   5,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamageBludgeoning,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.WeaponVersatile:       true,
				types.WeaponMasteryPush:     true,
			},
		},
	}
}
