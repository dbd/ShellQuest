package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateLightHammer() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponLightHammer,
		BaseName: "Light Hammer",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D4},
			DamageType:  types.DamageBludgeoning,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 20,
			RangeLong:   60,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackMelee:          true,
				types.AttackThrown:         true,
				types.WeaponLight:          true,
				types.WeaponMasteryNick:    true,
			},
		},
	}
}
