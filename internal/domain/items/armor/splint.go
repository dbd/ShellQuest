package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateSplint() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorSplint,
		BaseName: "Splint Armor",
		Weight:   60,
		Armor: &types.ArmorSpec{
			AC:                  17,
			Strength:            15,
			StealthDisadvantage: true,
			Category:            types.ArmorCategoryHeavy,
			Tags:                types.Tags{types.ArmorCategoryHeavy: true},
		},
	}
}
