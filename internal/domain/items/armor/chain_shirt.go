package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateChainShirt() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorChainShirt,
		BaseName: "Chain Shirt",
		Weight:   20,
		Armor: &types.ArmorSpec{
			AC:       13,
			Category: types.ArmorCategoryMedium,
			Tags:     types.Tags{types.ArmorCategoryMedium: true},
		},
	}
}
