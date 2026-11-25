package items

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

var weaponSpec = types.ItemTemplate{
	Key:      "weapon.sword",
	BaseName: "Sword",
	Weight:   3,
	Rarity:   types.RarityCommon,
	Weapon: &types.WeaponSpec{
		BaseDamage:  4,
		ToHit:       2,
		RangeNormal: 5,
		RangeLong:   10,
		Category:    types.WeaponCategoryMartial,
	},
}

var armorSpec = types.ItemTemplate{
	Key:      "armor.leather",
	BaseName: "Leather Armor",
	Weight:   10,
	Rarity:   types.RarityCommon,
	Armor: &types.ArmorSpec{
		AC:                  11,
		Category:            types.ArmorCategoryLight,
		StealthDisadvantage: false,
	},
}

// --- Item ---

func TestNewItem(t *testing.T) {
	spec := types.ItemTemplate{Key: "item.rope", BaseName: "Rope", Weight: 2}
	item, err := NewItem(spec)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if item.Name() != "Rope" {
		t.Errorf("expected Name=Rope, got %q", item.Name())
	}
	if item.Key() != "item.rope" {
		t.Errorf("expected Key=item.rope, got %q", item.Key())
	}
	if item.Type() != types.ItemItem {
		t.Errorf("expected ItemItem, got %v", item.Type())
	}
	if item.Weight() != 2 {
		t.Errorf("expected Weight=2, got %d", item.Weight())
	}
	if item.Rarity() != types.RarityCommon {
		t.Errorf("expected RarityCommon, got %v", item.Rarity())
	}
	if item.ID() == 0 {
		t.Error("expected non-zero ID")
	}
}

// --- WeaponItem ---

func TestNewWeapon_Success(t *testing.T) {
	w, err := NewWeapon(weaponSpec)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if w.Name() != "Sword" {
		t.Errorf("expected Name=Sword, got %q", w.Name())
	}
	if w.Type() != types.ItemWeapon {
		t.Errorf("expected ItemWeapon, got %v", w.Type())
	}
	if w.Weight() != 3 {
		t.Errorf("expected Weight=3, got %d", w.Weight())
	}
	if w.Rarity() != types.RarityCommon {
		t.Errorf("expected RarityCommon")
	}
	if w.ID() == 0 {
		t.Error("expected non-zero ID")
	}
	if w.Category() != types.WeaponCategoryMartial {
		t.Errorf("expected Martial, got %v", w.Category())
	}
	if w.BaseDamage() != 4 {
		t.Errorf("expected BaseDamage=4, got %d", w.BaseDamage())
	}
	if w.ToHit() != 2 {
		t.Errorf("expected ToHit=2, got %d", w.ToHit())
	}
	norm, long := w.Range()
	if norm != 5 || long != 10 {
		t.Errorf("expected range (5,10), got (%d,%d)", norm, long)
	}
	if w.Tags() == nil {
		t.Error("expected initialized Tags when not set")
	}
	if w.RollDamage() != nil {
		t.Error("expected nil RollDamage when DamageDice not set")
	}
}

func TestNewWeapon_NilSpec(t *testing.T) {
	spec := types.ItemTemplate{Key: "bad", BaseName: "Bad"}
	_, err := NewWeapon(spec)
	if err == nil {
		t.Error("expected error for nil weapon spec")
	}
}

func TestWeaponItem_GrantedFeature(t *testing.T) {
	w, _ := NewWeapon(weaponSpec)
	if w.GrantedFeature() != nil {
		t.Error("expected nil before set")
	}
	id := types.NewFeatureInstanceID()
	w.SetGrantedFeature(id)
	if w.GrantedFeature() == nil || *w.GrantedFeature() != id {
		t.Error("expected feature set")
	}
	w.ClearGrantedFeature()
	if w.GrantedFeature() != nil {
		t.Error("expected nil after clear")
	}
}

// --- ArmorItem ---

func TestNewArmor_Success(t *testing.T) {
	a, err := NewArmor(armorSpec)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if a.Name() != "Leather Armor" {
		t.Errorf("expected Name=Leather Armor, got %q", a.Name())
	}
	if a.Type() != types.ItemArmor {
		t.Errorf("expected ItemArmor, got %v", a.Type())
	}
	if a.Weight() != 10 {
		t.Errorf("expected Weight=10, got %d", a.Weight())
	}
	if a.Rarity() != types.RarityCommon {
		t.Errorf("expected RarityCommon")
	}
	if a.ID() == 0 {
		t.Error("expected non-zero ID")
	}
	if a.Category() != types.ArmorCategoryLight {
		t.Errorf("expected Light, got %v", a.Category())
	}
	if a.AC() != 11 {
		t.Errorf("expected AC=11, got %d", a.AC())
	}
	if a.StealthDisadvantage() {
		t.Error("expected Stealth=false")
	}
	if a.Strength() != 0 {
		t.Errorf("expected Strength=0, got %d", a.Strength())
	}
	if a.Tags() != nil {
		t.Error("expected nil Tags when not set")
	}
}

func TestNewArmor_NilSpec(t *testing.T) {
	spec := types.ItemTemplate{Key: "bad", BaseName: "Bad"}
	_, err := NewArmor(spec)
	if err == nil {
		t.Error("expected error for nil armor spec")
	}
}

func TestArmorItem_GrantedFeature(t *testing.T) {
	a, _ := NewArmor(armorSpec)
	if a.GrantedFeature() != nil {
		t.Error("expected nil before set")
	}
	id := types.NewFeatureInstanceID()
	a.SetGrantedFeature(id)
	if a.GrantedFeature() == nil || *a.GrantedFeature() != id {
		t.Error("expected feature set")
	}
	a.ClearGrantedFeature()
	if a.GrantedFeature() != nil {
		t.Error("expected nil after clear")
	}
}

// --- AsArmor / AsWeapon ---

func TestAsArmorAsWeapon(t *testing.T) {
	armor, _ := NewArmor(armorSpec)
	weapon, _ := NewWeapon(weaponSpec)
	plain, _ := NewItem(types.ItemTemplate{Key: "item.rope", BaseName: "Rope"})
	cases := []struct {
		name       string
		item       types.Item
		wantArmor  bool
		wantWeapon bool
	}{
		{"armor", armor, true, false},
		{"weapon", weapon, false, true},
		{"plain item", plain, false, false},
		{"nil", nil, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, ok := AsArmor(tc.item)
			if ok != tc.wantArmor || (a != nil) != tc.wantArmor {
				t.Errorf("AsArmor = (%v, %v), want ok %v", a, ok, tc.wantArmor)
			}
			w, ok := AsWeapon(tc.item)
			if ok != tc.wantWeapon || (w != nil) != tc.wantWeapon {
				t.Errorf("AsWeapon = (%v, %v), want ok %v", w, ok, tc.wantWeapon)
			}
		})
	}
	if a, _ := AsArmor(armor); a.Category() != armorSpec.Armor.Category {
		t.Errorf("AsArmor category = %v, want %v", a.Category(), armorSpec.Armor.Category)
	}
}

// --- Registry ---

// Registry was rewritten to match the feature implementation
// func TestRegistry_RegisterAndGet(t *testing.T) {
// 	reg := NewRegistry()
// 	tmpl := weaponSpec
// 	reg.Register(&tmpl)
// 	got := reg.Get("weapon.sword")
// 	if got == nil {
// 		t.Fatal("expected template, got nil")
// 	}
// 	if got.BaseName != "Sword" {
// 		t.Errorf("expected Sword, got %q", got.BaseName)
// 	}
// }
//
// func TestRegistry_Get_Missing(t *testing.T) {
// 	reg := NewRegistry()
// 	if got := reg.Get("nope"); got != nil {
// 		t.Error("expected nil for missing key")
// 	}
// }
//
// func TestRegistry_RegisterDefaultItems(t *testing.T) {
// 	reg := NewRegistry()
// 	RegisterDefaultItems(reg)
// 	if got := reg.Get("weapon.dagger"); got == nil {
// 		t.Error("expected dagger registered")
// 	}
// }
