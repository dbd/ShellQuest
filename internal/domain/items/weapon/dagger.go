package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateDagger() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponDagger,
		BaseName: "Dagger",
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D4},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 20, // Thrown range
			RangeLong:   60, // Long range with disadvantage
			Tags:        types.Tags{types.ItemWeapon: struct{}{}, types.AttackMelee: struct{}{}, types.WeaponFinesse: struct{}{}, types.WeaponLight: struct{}{}, types.AttackThrown: struct{}{}},
		},
	}
}
