package armor

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spec struct {
	key          types.ItemKey
	name         string
	templateFunc func() *types.ItemTemplate
}

// RegisterAll registers all class feature factories
func RegisterArmors(r *items.Registry) error {
	specs := []spec{
		// Light
		{key: types.ItemKeyArmorPadded, name: "Padded Armor", templateFunc: TemplatePadded},
		{key: types.ItemKeyArmorLeather, name: "Leather Armor", templateFunc: TemplateLeather},
		{key: types.ItemKeyArmorStuddedLeather, name: "Studded Leather Armor", templateFunc: TemplateStuddedLeather},
		// Medium
		{key: types.ItemKeyArmorHide, name: "Hide Armor", templateFunc: TemplateHide},
		{key: types.ItemKeyArmorChainShirt, name: "Chain Shirt", templateFunc: TemplateChainShirt},
		{key: types.ItemKeyArmorScaleMail, name: "Scale Mail", templateFunc: TemplateScaleMail},
		{key: types.ItemKeyArmorBreastplate, name: "Breastplate", templateFunc: TemplateBreastplate},
		{key: types.ItemKeyArmorHalfPlateArmor, name: "Half Plate Armor", templateFunc: TemplateHalfPlate},
		// Heavy
		{key: types.ItemKeyArmorRingMail, name: "Ring Mail", templateFunc: TemplateRingMail},
		{key: types.ItemKeyArmorChainMail, name: "Chain Mail", templateFunc: TemplateChainMail},
		{key: types.ItemKeyArmorSplint, name: "Splint Armor", templateFunc: TemplateSplint},
		{key: types.ItemKeyArmorPlate, name: "Plate Armor", templateFunc: TemplatePlate},
	}
	for _, spec := range specs {
		if err := r.RegisterFactory(spec.key, func(params map[string]any, ctx items.Ctx) (types.Item, error) {
			t := spec.templateFunc()
			i, err := items.NewArmor(*t)
			if err != nil {
				return nil, err
			}
			bp := i.ToParams()
			types.ApplyParams(bp, params)
			return i, nil
		}); err != nil {
			return fmt.Errorf("failed to register %s factory: %w", spec.name, err)
		}
	}

	return nil
}
