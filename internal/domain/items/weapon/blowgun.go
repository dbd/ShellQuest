package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateBlowgun() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponBlowgun,
		BaseName: "Blowgun",
		Weight:   1,
		Weapon: &types.WeaponSpec{
			BaseDamage:  1,
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategoryMartial,
			RangeNormal: 25,
			RangeLong:   100,
			Tags: types.Tags{
				types.WeaponCategoryMartial: true,
				types.ItemWeapon:            true,
				types.AttackRanged:          true,
				types.WeaponMasteryVex:      true,
			},
		},
	}
}
