package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// reduceTurnStarted is a skeleton; per-turn budget resets land here once
// Actor carries action budget state.
func reduceEquipItem(s *State, ev events.EquipItem) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil || ev.Item == nil {
		return nil
	}
	equipItem(a, ev.Item.ID())
	return nil
}

// equipItem puts an inventory item in its equipment slot and adds the weapon or
// armor feature it grants. Weapon and armor features are never saved; restore
// re-derives them through this helper.
func equipItem(a *Actor, itemID types.ItemInstanceID) {
	item := a.inventory.GetItem(itemID)
	if item == nil {
		return
	}
	equipment, ok := item.(items.Equipable)
	if !ok {
		return
	}
	switch equipment.Type() {
	case types.ItemWeapon:
		if weapon, ok := item.(items.Weapon); ok {
			feat := feature.NewWeapon(equipment.ID(), weapon)
			a.addFeature(feat)
			equipment.SetGrantedFeature(feat.ID())
			a.equipment.Weapon = &itemID
		}
	case types.ItemArmor:
		if armor, ok := item.(items.Armor); ok {
			feat := feature.NewArmor(equipment.ID(), armor)
			a.addFeature(feat)
			equipment.SetGrantedFeature(feat.ID())
			a.equipment.Armor = &itemID
		}
	}
}

// reduceTurnEnded is a skeleton.
func reduceUnequipItem(s *State, ev events.UnequipItem) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil || ev.Item == nil {
		return nil
	}
	item := a.inventory.GetItem(ev.Item.ID())
	if item == nil {
		return nil
	}
	var equipment items.Equipable
	var ok bool
	if equipment, ok = item.(items.Equipable); !ok {
		return nil
	}
	if ok = a.removeFeature(*equipment.GrantedFeature()); !ok {
		// log here
		return nil
	}
	equipment.ClearGrantedFeature()
	switch equipment.Type() {
	case types.ItemWeapon:
		a.equipment.Weapon = nil
	case types.ItemArmor:
		a.equipment.Armor = nil
	}
	return nil
}

// reduceTurnBudgetSpent is a skeleton.
func reduceDisposeItem(s *State, ev events.DisposeItem) []events.Event {
	return nil
}
func reduceGrantItem(s *State, ev events.GrantItem) []events.Event {
	return nil
}
