package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateChainMail() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorChainMail,
		BaseName: "Chain Mail",
		Weight:   55,
		Armor: &types.ArmorSpec{
			AC:                  16,
			Strength:            13,
			StealthDisadvantage: true,
			Category:            types.ArmorCategoryHeavy,
			Tags:                types.Tags{types.ArmorCategoryHeavy: true},
		},
	}
}
