package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateWarhammer() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponWarhammer,
		BaseName: "Warhammer",
		Weight:   5,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamageBludgeoning,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.ItemWeapon:        struct{}{},
				types.AttackMelee:       struct{}{},
				types.WeaponVersatile:   struct{}{},
				types.WeaponMasteryPush: struct{}{},
			},
		},
	}
}
