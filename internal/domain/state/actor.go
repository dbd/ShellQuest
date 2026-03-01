package state

import (
	"github.com/dbd/ShellQuest/internal/domain/effects"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Actor struct {
	id   types.ActorID
	name string

	// Player stats before mods/bonuses
	baseState types.Stats

	hp    int
	maxHp int

	classes []ClassProgress

	spellSlotState types.SpellSlotState

	features FeatureSet
	effects  effects.Manager

	allegiance types.Allegiance
}
