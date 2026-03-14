package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// reduceTurnStarted is a skeleton; per-turn budget resets land here once
// Actor carries action budget state.
func reduceEquipItem(s *State, ev events.EquipItem) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	item := a.inventory.GetItem(ev.ItemID)
	if item == nil {
		return
	}
	var equipment items.Equipable
	var ok bool
	if equipment, ok = item.(items.Equipable); !ok {
		return
	}
	switch equipment.Type() {
	case types.ItemWeapon:
		if weapon, ok := item.(items.Weapon); ok {
			feat := feature.NewWeapon(equipment.ID(), weapon)
			a.addFeature(feat)
			equipment.SetGrantedFeature(feat.ID())
			a.equipment.Weapon = &ev.ItemID
		}
	case types.ItemArmor:
		if armor, ok := item.(items.Armor); ok {
			feat := feature.NewArmor(equipment.ID(), armor)
			a.addFeature(feat)
			equipment.SetGrantedFeature(feat.ID())
			a.equipment.Armor = &ev.ItemID
		}
	}
}

// reduceTurnEnded is a skeleton.
func reduceUnequipItem(s *State, ev events.UnequipItem) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	item := a.inventory.GetItem(ev.ItemID)
	if item == nil {
		return
	}
	var equipment items.Equipable
	var ok bool
	if equipment, ok = item.(items.Equipable); !ok {
		return
	}
	if ok = a.removeFeature(*equipment.GrantedFeature()); !ok {
		// log here
		return
	}
	equipment.ClearGrantedFeature()
	switch equipment.Type() {
	case types.ItemWeapon:
		a.equipment.Weapon = nil
	case types.ItemArmor:
		a.equipment.Armor = nil
	}
}

// reduceTurnBudgetSpent is a skeleton.
func reduceDisposeItem(s *State, ev events.DisposeItem) {

}
func reduceGrantItem(s *State, ev events.GrantItem) {
}
