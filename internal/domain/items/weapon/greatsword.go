package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateGreatsword() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponGreatsword,
		BaseName: "Greatsword",
		Weight:   6,
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D6, dice.D6},
			DamageType: types.DamageSlashing,
			Category:   types.WeaponCategoryMartial,
			Tags: types.Tags{
				types.ItemWeapon:         struct{}{},
				types.AttackMelee:        struct{}{},
				types.WeaponHeavy:        struct{}{},
				types.WeaponTwoHanded:    struct{}{},
				types.WeaponMasteryGraze: struct{}{},
			},
		},
	}
}
