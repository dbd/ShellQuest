package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateLightCrossbow() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponLightCrossbow,
		BaseName: "Light Crossbow",
		Weight:   5,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D8},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 80,
			RangeLong:   320,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackRanged:         true,
				types.WeaponTwoHanded:      true,
				types.WeaponMasterySlow:    true,
			},
		},
	}
}
