package armor

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type armorCase struct {
	fn                  func() *types.ItemTemplate
	key                 types.ItemKey
	name                string
	ac                  int
	category            types.ArmorCategory
	stealthDisadvantage bool
	strengthReq         int
}

func TestArmorTemplates(t *testing.T) {
	cases := []armorCase{
		// Light
		{
			fn:                  TemplatePadded,
			key:                 types.ItemKeyArmorPadded,
			name:                "Padded Armor",
			ac:                  11,
			category:            types.ArmorCategoryLight,
			stealthDisadvantage: true,
		},
		{
			fn:       TemplateLeather,
			key:      types.ItemKeyArmorLeather,
			name:     "Leather Armor",
			ac:       11,
			category: types.ArmorCategoryLight,
		},
		{
			fn:       TemplateStuddedLeather,
			key:      types.ItemKeyArmorStuddedLeather,
			name:     "Studded Leather Armor",
			ac:       12,
			category: types.ArmorCategoryLight,
		},
		// Medium
		{
			fn:       TemplateHide,
			key:      types.ItemKeyArmorHide,
			name:     "Hide Armor",
			ac:       12,
			category: types.ArmorCategoryMedium,
		},
		{
			fn:       TemplateChainShirt,
			key:      types.ItemKeyArmorChainShirt,
			name:     "Chain Shirt",
			ac:       13,
			category: types.ArmorCategoryMedium,
		},
		{
			fn:                  TemplateScaleMail,
			key:                 types.ItemKeyArmorScaleMail,
			name:                "Scale Mail",
			ac:                  14,
			category:            types.ArmorCategoryMedium,
			stealthDisadvantage: true,
		},
		{
			fn:       TemplateBreastplate,
			key:      types.ItemKeyArmorBreastplate,
			name:     "Breastplate",
			ac:       14,
			category: types.ArmorCategoryMedium,
		},
		{
			fn:                  TemplateHalfPlate,
			key:                 types.ItemKeyArmorHalfPlateArmor,
			name:                "Half Plate Armor",
			ac:                  15,
			category:            types.ArmorCategoryMedium,
			stealthDisadvantage: true,
		},
		// Heavy
		{
			fn:                  TemplateRingMail,
			key:                 types.ItemKeyArmorRingMail,
			name:                "Ring Mail",
			ac:                  14,
			category:            types.ArmorCategoryHeavy,
			stealthDisadvantage: true,
		},
		{
			fn:                  TemplateChainMail,
			key:                 types.ItemKeyArmorChainMail,
			name:                "Chain Mail",
			ac:                  16,
			category:            types.ArmorCategoryHeavy,
			stealthDisadvantage: true,
			strengthReq:         13,
		},
		{
			fn:                  TemplateSplint,
			key:                 types.ItemKeyArmorSplint,
			name:                "Splint Armor",
			ac:                  17,
			category:            types.ArmorCategoryHeavy,
			stealthDisadvantage: true,
			strengthReq:         15,
		},
		{
			fn:                  TemplatePlate,
			key:                 types.ItemKeyArmorPlate,
			name:                "Plate Armor",
			ac:                  18,
			category:            types.ArmorCategoryHeavy,
			stealthDisadvantage: true,
			strengthReq:         15,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmpl := c.fn()
			if tmpl == nil {
				t.Fatal("nil template")
			}
			if tmpl.Key != c.key {
				t.Errorf("key: want %v, got %v", c.key, tmpl.Key)
			}
			if tmpl.BaseName != c.name {
				t.Errorf("name: want %q, got %q", c.name, tmpl.BaseName)
			}
			if tmpl.Armor == nil {
				t.Fatal("nil ArmorSpec")
			}
			if tmpl.Armor.AC != c.ac {
				t.Errorf("AC: want %d, got %d", c.ac, tmpl.Armor.AC)
			}
			if tmpl.Armor.Category != c.category {
				t.Errorf("category: want %v, got %v", c.category, tmpl.Armor.Category)
			}
			if tmpl.Armor.StealthDisadvantage != c.stealthDisadvantage {
				t.Errorf("stealthDisadvantage: want %v, got %v", c.stealthDisadvantage, tmpl.Armor.StealthDisadvantage)
			}
			if tmpl.Armor.Strength != c.strengthReq {
				t.Errorf("strengthReq: want %d, got %d", c.strengthReq, tmpl.Armor.Strength)
			}
		})
	}
}

func TestRegisterArmors(t *testing.T) {
	r := items.NewRegistry()
	if err := RegisterArmors(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegisterArmors_FactoriesWork(t *testing.T) {
	r := items.NewRegistry()
	if err := RegisterArmors(r); err != nil {
		t.Fatalf("RegisterArmors: %v", err)
	}

	keys := []types.ItemKey{types.ItemKeyArmorLeather, types.ItemKeyArmorPlate}
	for _, key := range keys {
		item, err := r.NewWithParams(key, nil, items.Ctx{})
		if err != nil {
			t.Errorf("NewWithParams(%v): %v", key, err)
			continue
		}
		if item == nil {
			t.Errorf("NewWithParams(%v): expected non-nil item", key)
		}
	}
}

func TestRegisterArmors_DuplicateIsError(t *testing.T) {
	r := items.NewRegistry()
	if err := RegisterArmors(r); err != nil {
		t.Fatalf("first RegisterArmors: %v", err)
	}
	if err := RegisterArmors(r); err == nil {
		t.Error("expected error on duplicate registration")
	}
}
