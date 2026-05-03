package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateHandaxe() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponHandaxe,
		BaseName: "Handaxe",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D6},
			DamageType:  types.DamageSlashing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 20,
			RangeLong:   60,
			Tags: types.Tags{
				types.ItemWeapon:       struct{}{},
				types.AttackMelee:      struct{}{},
				types.AttackThrown:     struct{}{},
				types.WeaponLight:      struct{}{},
				types.WeaponMasteryVex: struct{}{},
			},
		},
	}
}
