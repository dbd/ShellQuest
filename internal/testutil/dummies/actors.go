package dummies

import (
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

var fighterStats = types.Stats{Str: 15, Dex: 10, Con: 14, Int: 8, Wis: 10, Cha: 8}

func NewWizard(factory *state.Factory) (*state.Actor, error) {
	spells := []types.SpellKey{
		types.SpellFireBolt,
		types.SpellMagicMissile,
		types.SpellThunderwave,
		types.SpellBurningHands,
		types.SpellShield,
	}
	return Actor().
		Name("Bobert").
		HP(30).
		MoveSpeed(30).
		Groups(types.GroupKeyAdventurer).
		Class(types.ClassWizard, 1).
		KnownSpells(types.ClassWizard, spells...).
		PreparedSpells(types.ClassWizard, spells...).
		SpellSlots([10]int{10, 4, 2}).
		Build(factory)
}

func NewBarbarian(factory *state.Factory) (*state.Actor, error) {
	return Actor().
		Name("Bonk").
		HP(34).
		MoveSpeed(30).
		CR(10).
		Groups(types.GroupKeyAdventurer).
		Stats(fighterStats).
		Class(types.ClassBarbarian, 3).
		Build(factory)
}

func NewFighter(factory *state.Factory) (*state.Actor, error) {
	return Actor().
		Name("Egg").
		HP(34).
		MoveSpeed(30).
		Groups(types.GroupKeyAdventurer).
		Stats(fighterStats).
		Class(types.ClassFighter, 3).
		Build(factory)
}

func NewGoblin(factory *state.Factory) (*state.Actor, error) {
	return Actor().
		Name("Gorwin").
		HP(30).
		MoveSpeed(30).
		CR(10).
		Groups(types.GroupKeyGoblin).
		Species(types.SpeciesGoblin).
		Build(factory)
}
