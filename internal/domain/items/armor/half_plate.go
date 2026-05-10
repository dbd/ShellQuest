package armor

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplateHalfPlate() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorHalfPlateArmor,
		BaseName: "Half Plate Armor",
		Weight:   40,
		Armor: &types.ArmorSpec{
			AC:                  15,
			StealthDisadvantage: true,
			Category:            types.ArmorCategoryMedium,
			Tags:                types.Tags{types.ArmorCategoryMedium: true},
		},
	}
}
