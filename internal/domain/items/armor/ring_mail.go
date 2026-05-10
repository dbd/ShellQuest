package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateRingMail() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorRingMail,
		BaseName: "Ring Mail",
		Weight:   40,
		Armor: &types.ArmorSpec{
			AC:                  14,
			StealthDisadvantage: true,
			Category:            types.ArmorCategoryHeavy,
			Tags:                types.Tags{types.ArmorCategoryHeavy: true},
		},
	}
}
