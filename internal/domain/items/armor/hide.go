package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateHide() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorHide,
		BaseName: "Hide Armor",
		Weight:   12,
		Armor: &types.ArmorSpec{
			AC:       12,
			Category: types.ArmorCategoryMedium,
			Tags:     types.Tags{types.ArmorCategoryMedium: true},
		},
	}
}
