package events

import "github.com/dbd/ShellQuest/internal/domain/types"

type EquipItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (EquipItem) EventKind() string {
	return "Equip Item"
}

type UnequipItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (UnequipItem) EventKind() string {
	return "Unequip Item"
}

type DisposeItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (DisposeItem) EventKind() string {
	return "Dispose Item"
}

type GrantItem struct {
	TargetID types.ActorID
	ItemID   types.ItemInstanceID
}

func (GrantItem) EventKind() string {
	return "Grant Item"
}
