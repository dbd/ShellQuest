package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateSpear() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponSpear,
		BaseName: "Spear",
		Weight:   3,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D6},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 20,
			RangeLong:   60,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackMelee:          true,
				types.AttackThrown:         true,
				types.WeaponVersatile:      true,
				types.WeaponMasterySap:     true,
			},
		},
	}
}
