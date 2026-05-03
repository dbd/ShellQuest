package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateSickle() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponSickle,
		BaseName: "Sickle",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D4},
			DamageType: types.DamageSlashing,
			Category:   types.WeaponCategorySimple,
			Tags: types.Tags{
				types.ItemWeapon:        struct{}{},
				types.AttackMelee:       struct{}{},
				types.WeaponLight:       struct{}{},
				types.WeaponMasteryNick: struct{}{},
			},
		},
	}
}
