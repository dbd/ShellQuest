package weapon

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TemplateBattleaxe() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyWeaponBattleaxe,
		BaseName: "Battleaxe",
		Weapon: &types.WeaponSpec{
			DamageDice: dice.Dice{dice.D8},
			DamageType: types.DamageSlashing,
			Category:   types.WeaponCategoryMartial,
			Tags:       types.Tags{types.ItemWeapon: struct{}{}, types.AttackMelee: struct{}{}, types.WeaponMasteryTopple: struct{}{}, types.WeaponCategoryMartial: struct{}{}, types.AttackThrown: struct{}{}},
		},
	}
}
