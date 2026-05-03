package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateWarPick() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponWarPick,
		BaseName: "War Pick",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamagePiercing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.ItemWeapon:       struct{}{},
				types.AttackMelee:      struct{}{},
				types.WeaponVersatile:  struct{}{},
				types.WeaponMasterySap: struct{}{},
			},
		},
	}
}
