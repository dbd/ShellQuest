package fixtures

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateUnarmedStrike() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponUnarmedStrike,
		Category: types.ItemWeapon,
		BaseName: "Unarmed Strike",
		Weapon: &types.WeaponSpec{
			BaseDamage:  1,
			DamageType:  types.DamageBludgeoning,
			Category:    types.WeaponCategorySimple,
			RangeNormal: types.DistanceFeet(5),
			Tags:        types.Tags{types.WeaponCategorySimple: true, types.ItemWeapon: true, types.AttackMelee: true},
		},
	}
}
