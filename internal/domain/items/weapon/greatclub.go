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
				types.ItemWeapon:        struct{}{},
				types.AttackMelee:       struct{}{},
				types.WeaponTwoHanded:   struct{}{},
				types.WeaponMasteryPush: struct{}{},
			},
		},
	}
}
