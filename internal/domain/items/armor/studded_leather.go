package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateStuddedLeather() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorStuddedLeather,
		BaseName: "Studded Leather Armor",
		Weight:   13,
		Armor: &types.ArmorSpec{
			AC:       12,
			Category: types.ArmorCategoryLight,
			Tags:     types.Tags{types.ArmorCategoryLight: true},
		},
	}
}
