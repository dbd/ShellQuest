package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateQuarterstaff() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponQuarterstaff,
		BaseName: "Quarterstaff",
		Weight:   4,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D6},
			DamageType: types.DamageBludgeoning,
			Category:   types.WeaponCategorySimple,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackMelee:          true,
				types.WeaponVersatile:      true,
				types.WeaponMasteryTopple:  true,
			},
		},
	}
}
