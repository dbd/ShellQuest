package weapon

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestRegisterWeapons(t *testing.T) {
	r := items.NewRegistry()
	if err := RegisterWeapons(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegisterWeapons_FactoriesWork(t *testing.T) {
	r := items.NewRegistry()
	if err := RegisterWeapons(r); err != nil {
		t.Fatalf("RegisterWeapons: %v", err)
	}

	keys := []types.ItemKey{types.ItemKeyWeaponUnarmedStrike, types.ItemKeyWeaponDagger}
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

func TestRegisterWeapons_DuplicateIsError(t *testing.T) {
	r := items.NewRegistry()
	if err := RegisterWeapons(r); err != nil {
		t.Fatalf("first RegisterWeapons: %v", err)
	}
	if err := RegisterWeapons(r); err == nil {
		t.Error("expected error on duplicate registration")
	}
}
