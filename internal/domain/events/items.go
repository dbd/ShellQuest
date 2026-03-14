package events

import "github.com/dbd/ShellQuest/internal/domain/types"

// EquipItem moves an item from an actor's inventory into an equipped slot.
type EquipItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (EquipItem) EventKind() string {
	return "Equip Item"
}

// UnequipItem moves an item from an equipped slot back into inventory.
type UnequipItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (UnequipItem) EventKind() string {
	return "Unequip Item"
}

// DisposeItem permanently removes an item from an actor's inventory (used,
// destroyed, or dropped).
type DisposeItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (DisposeItem) EventKind() string {
	return "Dispose Item"
}

// GrantItem adds an item instance to an actor's inventory.
type GrantItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (GrantItem) EventKind() string {
	return "Grant Item"
}
