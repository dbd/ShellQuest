package fixtures

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateLeather() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorLeather,
		Category: types.ItemArmor,
		BaseName: "Leather Armor",
		Weight:   10,
		Armor: &types.ArmorSpec{
			AC:       11,
			Category: types.ArmorCategoryLight,
			Tags:     types.Tags{types.ArmorCategoryLight: true},
		},
	}
}
