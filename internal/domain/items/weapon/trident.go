package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateTrident() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponTrident,
		BaseName: "Trident",
		Weight:   4,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D8},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategoryMartial,
			RangeNormal: 20,
			RangeLong:   60,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackMelee:           true,
				types.AttackThrown:          true,
				types.WeaponVersatile:       true,
				types.WeaponMasteryTopple:   true,
			},
		},
	}
}
