package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateLance() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponLance,
		BaseName: "Lance",
		Weight:   6,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D10},
			DamageType: types.DamagePiercing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.ItemWeapon:          struct{}{},
				types.AttackMelee:         struct{}{},
				types.WeaponHeavy:         struct{}{},
				types.WeaponTwoHanded:     struct{}{},
				types.WeaponMasteryTopple: struct{}{},
			},
		},
	}
}
