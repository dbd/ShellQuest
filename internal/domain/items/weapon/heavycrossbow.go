package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateHeavyCrossbow() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponHeavyCrossbow,
		BaseName: "Heavy Crossbow",
		Weight:   18,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D10},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategoryMartial,
			RangeNormal: 100,
			RangeLong:   400,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackRanged:          true,
				types.WeaponHeavy:           true,
				types.WeaponTwoHanded:       true,
				types.WeaponMasteryPush:     true,
			},
		},
	}
}
