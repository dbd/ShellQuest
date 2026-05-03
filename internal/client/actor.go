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
	Dead               bool
	IsPlayerControlled bool
	Weapon             game.WeaponSnapshot
	Armor              game.ArmorSnapshot
	PreparedSpells     []types.SpellKey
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
