package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestActor_Accessors(t *testing.T) {
	f := &Factory{}
	cfg := ActorConfig{
		ActorID:       types.ActorID(42),
		Name:          "Hero",
		Hp:            25,
		Maxhp:         30,
		BaseMoveSpeed: 30,
	}
	actor, _ := f.NewActor(cfg)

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
	if eq := actor.Equipment(); eq.Weapon != nil || eq.Armor != nil {
		t.Error("Equipment: expected nil weapon and armor")
	}
	if inv := actor.Inventory(); len(inv) != 0 {
		t.Error("Inventory: expected empty")
	}
	if actor.EquippedArmor() != nil {
		t.Error("EquippedArmor: expected nil")
	}
	if actor.EquippedWeapon() != nil {
		t.Error("EquippedWeapon: expected nil")
	}
}

func TestActor_IsDead_WhenHPZero(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(ActorConfig{ActorID: 1, Hp: 0, Maxhp: 10})
	if !actor.IsDead() {
		t.Error("expected dead when HP=0")
	}
}

func TestActor_Stats(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(ActorConfig{ActorID: 1, Hp: 10, Maxhp: 10})
	stats := actor.Stats()
	if stats.Str != 0 {
		t.Errorf("expected Str=0, got %d", stats.Str)
	}
}

func TestActor_Effects(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(ActorConfig{ActorID: 1, Hp: 10, Maxhp: 10})
	effs := actor.Effects()
	if effs.Count() != 0 {
		t.Errorf("Effects: expected 0 effects, got %d", effs.Count())
	}
}

// TestActor_BadEquipment verifies that EquippedArmor/Weapon return nil when the
// equipment slot points to an item ID not present in the inventory.
func TestActor_BadEquipment(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(ActorConfig{ActorID: 1, Hp: 10, Maxhp: 10})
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
