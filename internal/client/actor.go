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
	Actions            []types.ActionOption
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

// Option returns the first option the server listed for action.
func (a ActorFrame) Option(action types.ActionType) (types.ActionOption, bool) {
	for _, o := range a.Actions {
		if o.Action == action {
			return o, true
		}
	}
	return types.ActionOption{}, false
}

// Options returns every option the server listed for action.
func (a ActorFrame) Options(action types.ActionType) []types.ActionOption {
	var opts []types.ActionOption
	for _, o := range a.Actions {
		if o.Action == action {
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
