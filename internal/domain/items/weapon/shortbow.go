package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateShortbow() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponShortbow,
		BaseName: "Shortbow",
		Weight:   2,
		Weapon: &types.WeaponSpec{
			DamageDice:  dice.Dice{dice.D6},
			DamageType:  types.DamagePiercing,
			Category:    types.WeaponCategorySimple,
			RangeNormal: 80,
			RangeLong:   320,
			Tags: types.Tags{
				types.ItemWeapon:       struct{}{},
				types.AttackRanged:     struct{}{},
				types.WeaponTwoHanded:  struct{}{},
				types.WeaponMasteryVex: struct{}{},
			},
		},
	}
}
