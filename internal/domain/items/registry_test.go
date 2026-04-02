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
