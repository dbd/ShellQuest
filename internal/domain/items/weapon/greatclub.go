package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateGreatclub() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponGreatclub,
		BaseName: "Greatclub",
		Weight:   10,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamageBludgeoning,
			Category:   types.WeaponCategorySimple,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackMelee:          true,
				types.WeaponTwoHanded:      true,
				types.WeaponMasteryPush:    true,
			},
		},
	}
}
