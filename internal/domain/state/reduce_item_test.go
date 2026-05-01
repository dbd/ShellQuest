package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// --- reduceEquipItem ---

func TestReduceEquipItem_Weapon(t *testing.T) {
	actorID := types.ActorID(1)
	inv, itemID := makeWeaponInventory(testWeaponSpec)
	s, actor := newActorInState(t, actorID, 10)
	actor.inventory = inv

	before := len(actor.Features())
	Reduce(s, events.EquipItem{TargetID: actorID, ItemID: itemID})

	a, _ := s.Actor(actorID)
	if a.EquippedWeapon() == nil {
		t.Error("expected weapon equipped")
	}
	if len(a.Features()) != before+1 {
		t.Errorf("expected %d features after equip, got %d", before+1, len(a.Features()))
	}
}

func TestReduceEquipItem_Armor(t *testing.T) {
	actorID := types.ActorID(1)
	inv, itemID := makeArmorInventory(testArmorSpec)
	s, actor := newActorInState(t, actorID, 10)
	actor.inventory = inv

	before := len(actor.Features())
	Reduce(s, events.EquipItem{TargetID: actorID, ItemID: itemID})

	a, _ := s.Actor(actorID)
	if a.EquippedArmor() == nil {
		t.Error("expected armor equipped")
	}
	if len(a.Features()) != before+1 {
		t.Errorf("expected %d features after equip, got %d", before+1, len(a.Features()))
	}
}

func TestReduceEquipItem_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{})
	Reduce(s, events.EquipItem{TargetID: 99, ItemID: 1})
}

func TestReduceEquipItem_ItemNotInInventory_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)
	a, _ := s.Actor(actorID)
	before := a.Equipment()
	Reduce(s, events.EquipItem{TargetID: actorID, ItemID: 999})
	a, _ = s.Actor(actorID)
	after := a.Equipment()
	if after.Weapon != before.Weapon || after.Armor != before.Armor {
		t.Error("expected equipment unchanged when item not in inventory")
	}
}

func TestReduceEquipItem_NotEquipable_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	inv, itemID := makeItemInventory()
	s, actor := newActorInState(t, actorID, 10)
	actor.inventory = inv

	Reduce(s, events.EquipItem{TargetID: actorID, ItemID: itemID})

	a, _ := s.Actor(actorID)
	if a.EquippedWeapon() != nil || a.EquippedArmor() != nil {
		t.Error("expected no equipment for non-Equipable item")
	}
}

// --- reduceUnequipItem ---

func TestReduceUnequipItem_Weapon(t *testing.T) {
	actorID := types.ActorID(1)
	inv, itemID := makeWeaponInventory(testWeaponSpec)
	s, actor := newActorInState(t, actorID, 10)
	actor.inventory = inv

	baseline := len(actor.Features())
	Reduce(s, events.EquipItem{TargetID: actorID, ItemID: itemID})
	Reduce(s, events.UnequipItem{TargetID: actorID, ItemID: itemID})

	a, _ := s.Actor(actorID)
	if a.EquippedWeapon() != nil {
		t.Error("expected weapon unequipped")
	}
	if len(a.Features()) != baseline {
		t.Errorf("expected %d features after unequip, got %d", baseline, len(a.Features()))
	}
}

func TestReduceUnequipItem_Armor(t *testing.T) {
	actorID := types.ActorID(1)
	inv, itemID := makeArmorInventory(testArmorSpec)
	s, actor := newActorInState(t, actorID, 10)
	actor.inventory = inv

	baseline := len(actor.Features())
	Reduce(s, events.EquipItem{TargetID: actorID, ItemID: itemID})
	Reduce(s, events.UnequipItem{TargetID: actorID, ItemID: itemID})

	a, _ := s.Actor(actorID)
	if a.EquippedArmor() != nil {
		t.Error("expected armor unequipped")
	}
	if len(a.Features()) != baseline {
		t.Errorf("expected %d features after unequip, got %d", baseline, len(a.Features()))
	}
}

func TestReduceUnequipItem_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{})
	Reduce(s, events.UnequipItem{TargetID: 99, ItemID: 1})
}

func TestReduceUnequipItem_ItemNotInInventory_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)
	Reduce(s, events.UnequipItem{TargetID: actorID, ItemID: 999})
}

func TestReduceUnequipItem_NotEquipable_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	inv, itemID := makeItemInventory()
	s, actor := newActorInState(t, actorID, 10)
	actor.inventory = inv
	Reduce(s, events.UnequipItem{TargetID: actorID, ItemID: itemID})
}

// TestReduceUnequipItem_FeatureAlreadyRemoved covers the !ok branch in removeFeature:
// equip a weapon (grants feature), remove the feature directly,
// then unequip — removeFeature returns false (already gone).
func TestReduceUnequipItem_FeatureAlreadyRemoved_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	inv, itemID := makeWeaponInventory(testWeaponSpec)
	s, actor := newActorInState(t, actorID, 10)
	actor.inventory = inv

	Reduce(s, events.EquipItem{TargetID: actorID, ItemID: itemID})

	a, _ := s.Actor(actorID)
	var featID types.FeatureInstanceID
	for _, feat := range a.Features() {
		featID = feat.ID()
	}

	Reduce(s, events.RemoveFeature{TargetID: actorID, InstanceID: featID})
	Reduce(s, events.UnequipItem{TargetID: actorID, ItemID: itemID})
}

// --- reduceDisposeItem / reduceGrantItem (empty stubs) ---

func TestReduceDisposeItem_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{})
	Reduce(s, events.DisposeItem{TargetID: 99})
}

func TestReduceGrantItem_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{})
	Reduce(s, events.GrantItem{TargetID: 99})
}
