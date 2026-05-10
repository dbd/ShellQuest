package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplatePadded() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorPadded,
		BaseName: "Padded Armor",
		Weight:   8,
		Armor: &types.ArmorSpec{
			AC:                  11,
			StealthDisadvantage: true,
			Category:            types.ArmorCategoryLight,
			Tags:                types.Tags{types.ArmorCategoryLight: true},
		},
	}
}
