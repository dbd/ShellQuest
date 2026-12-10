package client

import (
	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
)

type ActorFrame struct {
	id                 types.ActorID
	Name               string
	GroupKeys          []types.GroupKey
	HP, MaxHP          int
	XP                 int
	Dead               bool
	IsPlayerControlled bool
	Weapon             game.WeaponSnapshot
	Armor              game.ArmorSnapshot
	PreparedSpells     []types.PreparedSpellEntry
	Effects            []types.Effect
	Budget             types.TurnBudget
	SpellSlots         [10]int
	ControllerOptions  []types.ControllerOption
	Classes            []game.ClassSnapshot
	Inventory          []game.InventoryItem
	Stats              types.Stats
	Species            types.SpeciesKey
}

func (a ActorFrame) IsDead() bool      { return a.Dead }
func (a ActorFrame) ID() types.ActorID { return a.id }
func (a ActorFrame) Groups() []faction.Group {
	groups := []faction.Group{}
	for _, k := range a.GroupKeys {
		if g, ok := faction.Lookup(k); ok {
			groups = append(groups, g)
		}
	}
	return groups
}

// Option returns the first option of kind the server listed.
func (a ActorFrame) Option(kind types.OptionKind) (types.ControllerOption, bool) {
	for _, o := range a.ControllerOptions {
		if o.Kind == kind {
			return o, true
		}
	}
	return types.ControllerOption{}, false
}

// Options returns every option of kind the server listed.
func (a ActorFrame) Options(kind types.OptionKind) []types.ControllerOption {
	var opts []types.ControllerOption
	for _, o := range a.ControllerOptions {
		if o.Kind == kind {
			opts = append(opts, o)
		}
	}
	return opts
}

func (a ActorFrame) TurnBudget() types.TurnBudget { return a.Budget }
func (a ActorFrame) SpellSlotsRemaining() [10]int { return a.SpellSlots }
func (a ActorFrame) HasAnyEffect(e []types.EffectType) bool {
	for _, eff := range a.Effects {
		for _, t := range e {
			if eff.Type == t {
				return true
			}
		}
	}
	return false
}
