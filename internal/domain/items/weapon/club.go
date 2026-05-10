package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateClub() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponClub,
		BaseName: "Club",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D4},
			DamageType: types.DamageBludgeoning,
			Category:   types.WeaponCategorySimple,
			Tags: types.Tags{
				types.WeaponCategorySimple: true,
				types.ItemWeapon:           true,
				types.AttackMelee:          true,
				types.WeaponLight:          true,
				types.WeaponMasterySlow:    true,
			},
		},
	}
}
