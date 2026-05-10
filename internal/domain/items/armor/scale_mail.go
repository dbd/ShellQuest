package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateScaleMail() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorScaleMail,
		BaseName: "Scale Mail",
		Weight:   45,
		Armor: &types.ArmorSpec{
			AC:                  14,
			StealthDisadvantage: true,
			Category:            types.ArmorCategoryMedium,
			Tags:                types.Tags{types.ArmorCategoryMedium: true},
		},
	}
}
