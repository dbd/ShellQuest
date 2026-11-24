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

func TestRegistry_RegisterTemplate_RejectsWeaponOrArmor(t *testing.T) {
	r := items.NewRegistry()
	err := r.RegisterTemplate(types.ItemTemplate{Key: "item.sword", Weapon: &types.WeaponSpec{BaseDamage: 6}})
	if err == nil {
		t.Error("expected error registering a weapon template as a plain item")
	}
}
