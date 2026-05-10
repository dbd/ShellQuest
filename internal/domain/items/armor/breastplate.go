package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateBreastplate() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorBreastplate,
		BaseName: "Breastplate",
		Weight:   20,
		Armor: &types.ArmorSpec{
			AC:       14,
			Category: types.ArmorCategoryMedium,
			Tags:     types.Tags{types.ArmorCategoryMedium: true},
		},
	}
}
