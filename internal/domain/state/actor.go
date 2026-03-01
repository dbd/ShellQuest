package state

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/feature"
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

	features feature.Manager
	effects  effect.Manager

	allegiance types.Allegiance
}
