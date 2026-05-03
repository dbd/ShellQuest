package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateFlail() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponFlail,
		BaseName: "Flail",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamageBludgeoning,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.ItemWeapon:       struct{}{},
				types.AttackMelee:      struct{}{},
				types.WeaponMasterySap: struct{}{},
			},
		},
	}
}
