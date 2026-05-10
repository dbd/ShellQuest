package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateJavelin() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponJavelin,
		BaseName: "Javelin",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D6},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 30,
			RangeLong:   120,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackMelee:          true,
				types.AttackThrown:         true,
				types.WeaponMasterySlow:    true,
			},
		},
	}
}
