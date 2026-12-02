package items_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestRegistry_RegisterFactory_And_New(t *testing.T) {
	r := items.NewRegistry()
	key := types.ItemKey("weapon.sword")
	called := false
	err := r.RegisterFactory(key, func(params map[string]any, ctx items.Ctx) (types.Item, error) {
		called = true
		w, _ := items.NewWeapon(types.ItemTemplate{Key: key, BaseName: "Sword", Weapon: &types.WeaponSpec{BaseDamage: 6}})
		var i types.Item = w
		return i, nil
	})
	if err != nil {
		t.Fatalf("RegisterFactory: %v", err)
	}

	item, err := r.NewWithParams(key, nil, items.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	if !called {
		t.Error("expected factory to be called")
	}
	if item == nil {
		t.Error("expected non-nil item")
	}
}

func TestRegistry_RegisterFactory_InvalidKey_IsError(t *testing.T) {
	r := items.NewRegistry()
	err := r.RegisterFactory(types.ItemKeyInvalid, func(_ map[string]any, _ items.Ctx) (types.Item, error) {
		return nil, nil
	})
	if err == nil {
		t.Error("expected error for invalid key")
	}
}

func TestRegistry_RegisterFactory_Duplicate_IsError(t *testing.T) {
	r := items.NewRegistry()
	key := types.ItemKey("armor.leather")
	f := func(_ map[string]any, _ items.Ctx) (types.Item, error) { return nil, nil }
	if err := r.RegisterFactory(key, f); err != nil {
		t.Fatalf("first RegisterFactory: %v", err)
	}
	if err := r.RegisterFactory(key, f); err == nil {
		t.Error("expected error on duplicate registration")
	}
}

func TestRegistry_NewWithParams_UnknownKey_IsError(t *testing.T) {
	r := items.NewRegistry()
	_, err := r.NewWithParams(types.ItemKey("unknown.item"), nil, items.Ctx{})
	if err == nil {
		t.Error("expected error for unknown item key")
	}
}

// TestRegistry_RegisterTemplate_RoundTrip verifies a plain item rebuilt from its
// saved params keeps its key, ID and name.
func TestRegistry_RegisterTemplate_RoundTrip(t *testing.T) {
	tmpl := types.ItemTemplate{Key: "item.rope", BaseName: "Rope", Weight: 2}
	r := items.NewRegistry()
	if err := r.RegisterTemplate(tmpl); err != nil {
		t.Fatalf("RegisterTemplate: %v", err)
	}
	orig, err := items.NewItem(tmpl)
	if err != nil {
		t.Fatalf("NewItem: %v", err)
	}

	got, err := r.NewWithParams(orig.Key(), types.FlattenParams(orig.ToParams()), items.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	if got.Key() != tmpl.Key {
		t.Errorf("Key: want %v, got %v", tmpl.Key, got.Key())
	}
	if got.ID() != orig.ID() {
		t.Errorf("ID: want %d, got %d", orig.ID(), got.ID())
	}
	if got.Name() != "Rope" {
		t.Errorf("Name: want Rope, got %q", got.Name())
	}
	if got.Type() != types.ItemItem {
		t.Errorf("Type: want ItemItem, got %v", got.Type())
	}
}

// TestRegistry_RegisterTemplate_KeepsOwnKey verifies an item whose own key
// differs from its template's keeps that key through save and rebuild.
func TestRegistry_RegisterTemplate_KeepsOwnKey(t *testing.T) {
	tmpl := types.ItemTemplate{Key: "item.rope", BaseName: "Rope", Weight: 2}
	r := items.NewRegistry()
	if err := r.RegisterTemplate(tmpl); err != nil {
		t.Fatalf("RegisterTemplate: %v", err)
	}
	orig, err := items.NewItem(tmpl)
	if err != nil {
		t.Fatalf("NewItem: %v", err)
	}
	types.ApplyParams(orig.ToParams(), map[string]any{"key": "item.rope.elven"})
	if orig.Key() != "item.rope.elven" {
		t.Fatalf("own key not set: got %v", orig.Key())
	}

	got, err := r.NewWithParams(tmpl.Key, types.FlattenParams(orig.ToParams()), items.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	if got.Key() != "item.rope.elven" {
		t.Errorf("Key: want item.rope.elven, got %v", got.Key())
	}
}

func TestRegistry_RegisterTemplate_RejectsWeaponAndArmor(t *testing.T) {
	r := items.NewRegistry()
	err := r.RegisterTemplate(types.ItemTemplate{Key: "item.sword", Weapon: &types.WeaponSpec{}, Armor: &types.ArmorSpec{}})
	if err == nil {
		t.Error("expected error registering a template with both a weapon and an armor spec")
	}
}

// TestRegistry_RegisterTemplate_Kinds verifies the template's spec picks the
// item kind, and that items built from one template do not share its tags.
func TestRegistry_RegisterTemplate_Kinds(t *testing.T) {
	data := []struct {
		tmpl types.ItemTemplate
		kind types.ItemCategory
	}{
		{types.ItemTemplate{Key: "item.sword", Weapon: &types.WeaponSpec{Tags: types.Tags{types.AttackMelee: true}}}, types.ItemWeapon},
		{types.ItemTemplate{Key: "item.mail", Armor: &types.ArmorSpec{Tags: types.Tags{types.ArmorCategoryHeavy: true}}}, types.ItemArmor},
		{types.ItemTemplate{Key: "item.rope"}, types.ItemItem},
	}
	for _, d := range data {
		r := items.NewRegistry()
		if err := r.RegisterTemplate(d.tmpl); err != nil {
			t.Fatalf("RegisterTemplate(%v): %v", d.tmpl.Key, err)
		}
		first, err := r.NewWithParams(d.tmpl.Key, nil, items.Ctx{})
		if err != nil {
			t.Fatalf("NewWithParams(%v): %v", d.tmpl.Key, err)
		}
		if first.Type() != d.kind {
			t.Errorf("%v: expected kind %v, got %v", d.tmpl.Key, d.kind, first.Type())
		}

		specTags(first).Add(types.DamageFire)
		second, err := r.NewWithParams(d.tmpl.Key, nil, items.Ctx{})
		if err != nil {
			t.Fatalf("NewWithParams(%v): %v", d.tmpl.Key, err)
		}
		if specTags(second).Has(types.DamageFire) {
			t.Errorf("%v: second item shares the first item's tags", d.tmpl.Key)
		}
	}
}

func specTags(i types.Item) types.Tags {
	spec, ok := i.ToParams()["spec"]
	if !ok {
		return types.Tags{}
	}
	tmpl := spec.Get().(types.ItemTemplate)
	switch {
	case tmpl.Weapon != nil:
		return tmpl.Weapon.Tags
	case tmpl.Armor != nil:
		return tmpl.Armor.Tags
	default:
		return types.Tags{}
	}
}
