package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestActor_Accessors(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{
		"id":            uint64(42),
		"name":          "Hero",
		"hp":            25,
		"maxHp":         30,
		"baseMoveSpeed": 30,
	})

	if actor.ID() != 42 {
		t.Errorf("ID: expected 42, got %d", actor.ID())
	}
	if actor.Name() != "Hero" {
		t.Errorf("Name: expected Hero, got %q", actor.Name())
	}
	if actor.HP() != 25 {
		t.Errorf("HP: expected 25, got %d", actor.HP())
	}
	if actor.MaxHP() != 30 {
		t.Errorf("MaxHP: expected 30, got %d", actor.MaxHP())
	}
	if actor.IsDead() {
		t.Error("expected not dead")
	}
	if actor.Movement() != 30 {
		t.Errorf("Movement: expected 30, got %d", actor.Movement())
	}
	if actor.ClassLevel(types.ClassBarbarian) != 0 {
		t.Error("ClassLevel: expected 0 for unset class")
	}
	if slots := actor.SpellSlotsRemaining(); slots[1] != 0 {
		t.Error("SpellSlotsRemaining: expected 0")
	}
	if eq := actor.Equipment(); eq.Weapon == nil || eq.Armor != nil {
		t.Error("Equipment: expected weapon set to unarmed strike, armor nil")
	}
	if inv := actor.Inventory(); len(inv) != 1 {
		t.Errorf("Inventory: expected 1 item (unarmed strike), got %d", len(inv))
	}
	if actor.EquippedArmor() != nil {
		t.Error("EquippedArmor: expected nil")
	}
	if actor.EquippedWeapon() == nil {
		t.Error("EquippedWeapon: expected unarmed strike")
	}
}

func TestActor_IsDead_WhenHPZero(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 0, "maxHp": 10})
	if !actor.IsDead() {
		t.Error("expected dead when HP=0")
	}
}

func TestActor_Stats(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 10, "maxHp": 10})
	stats := actor.Stats()
	if stats.Str != 10 {
		t.Errorf("expected Str=10, got %d", stats.Str)
	}
}

// TestActor_BadEquipment verifies that EquippedArmor/Weapon return nil when the
// equipment slot points to an item ID not present in the inventory.
func TestActor_BadEquipment(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 10, "maxHp": 10})
	itemID := types.NewItemInstanceID()
	actor.equipment.Weapon = &itemID
	actor.equipment.Armor = &itemID
	if actor.EquippedArmor() != nil {
		t.Error("EquippedArmor: expected nil when item not in inventory")
	}
	if actor.EquippedWeapon() != nil {
		t.Error("EquippedWeapon: expected nil when item not in inventory")
	}
}
