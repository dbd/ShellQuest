package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateUnarmedStrike() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponUnarmedStrike,
		BaseName: "Unarmed Strike",
		Weapon: &types.WeaponSpec{
			BaseDamage:  1,
			DamageType:  types.DamageBludgeoning,
			RangeNormal: types.DistanceFeet(5),
			Tags:        types.Tags{types.ItemWeapon: struct{}{}, types.AttackMelee: struct{}{}},
		},
	}
}
