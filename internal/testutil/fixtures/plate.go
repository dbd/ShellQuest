package fixtures

import "github.com/dbd/ShellQuest/internal/domain/types"

func TemplatePlate() *types.ItemTemplate {
	return &types.ItemTemplate{
		Key:      types.ItemKeyArmorPlate,
		Category: types.ItemArmor,
		BaseName: "Plate Armor",
		Weight:   65,
		Armor: &types.ArmorSpec{
			AC:                  18,
			Strength:            15,
			StealthDisadvantage: true,
			Category:            types.ArmorCategoryHeavy,
			Tags:                types.Tags{types.ArmorCategoryHeavy: true},
		},
	}
}
