package events

import "github.com/dbd/ShellQuest/internal/domain/types"

const TypeSpellCast = "TypeSpellCast"

type SpellCast struct {
	ActorID   types.ActorID
	SpellKey  types.SpellKey
	SlotLevel int
}

func (SpellCast) EventKind() string {
	return TypeSpellCast
}

const TypeSpellSlotUsed = "TypeSpellSlotUsed"

type SpellSlotUsed struct {
	ActorID   types.ActorID
	SlotLevel int
	SpellKey  types.SpellKey
}

func (SpellSlotUsed) EventKind() string {
	return TypeSpellSlotUsed
}
