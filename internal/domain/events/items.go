package events

import "github.com/dbd/ShellQuest/internal/domain/types"

// EquipItem moves an item from an actor's inventory into an equipped slot.
// Item is the inventory item the resolver validated; reducers still equip it
// by ID from the actor's own inventory.
const TypeEquipItem = "TypeEquipItem"

type EquipItem struct {
	TargetID types.ActorID
	Item     types.Item
}

func (EquipItem) EventKind() string {
	return TypeEquipItem
}

// UnequipItem moves an item from an equipped slot back into inventory.
// Item is the equipped item; reducers still unequip it by ID from the actor's
// own inventory.
const TypeUnequipItem = "TypeUnequipItem"

type UnequipItem struct {
	TargetID types.ActorID
	Item     types.Item
}

func (UnequipItem) EventKind() string {
	return TypeUnequipItem
}

// DisposeItem permanently removes an item from an actor's inventory (used,
// destroyed, or dropped).
const TypeDisposeItem = "TypeDisposeItem"

type DisposeItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (DisposeItem) EventKind() string {
	return TypeDisposeItem
}

// GrantItem adds an item instance to an actor's inventory.
const TypeGrantItem = "TypeGrantItem"

type GrantItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (GrantItem) EventKind() string {
	return TypeGrantItem
}
