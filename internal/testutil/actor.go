// Package testutil provides test helpers for domain package tests.
package testutil

import (
	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func NewMockActor(id types.ActorID) *Actor {
	return &Actor{
		ActorID: id,
		Feats:   &MockFeatureManager{},
		Effs:    &MockEffectManager{effects: []*types.Effect{}},
	}
}

// Actor is a configurable stub satisfying types.Combatant and the interfaces
// required by resolve.Combatant and rules.TurnActor. Use With* methods to
// configure fields; do not define local wrapper types in individual tests.
type Actor struct {
	ActorID            types.ActorID
	BaseStats          types.Stats
	HP                 int
	MaxHP              int
	Prof               int
	Classes            map[types.ClassKey]int
	SpellSlots         [10]int
	SpellClasses       map[types.SpellKey]types.ClassKey
	PreparedSpellsList []types.SpellKey
	Feats              *MockFeatureManager
	Effs               *MockEffectManager
	BaseMoveSpd        types.DistanceFeet
	Budget             types.TurnBudget
	Equip              types.ActorEquipment
	Inv                types.Inventory
	Armor              items.Armor
	Weapon             items.Weapon
	Shield             items.Shield
	FactionGroups      []faction.Group
	Resource           *types.Resource
	Profs              types.Tags
}

func (a *Actor) Proficiencies() types.Tags {
	if a.Profs == nil {
		return types.Tags{}
	}
	return a.Profs
}

func (a *Actor) ID() types.ActorID                      { return a.ActorID }
func (a *Actor) IsDead() bool                           { return a.HP <= 0 }
func (a *Actor) Stats() types.Stats                     { return a.BaseStats }
func (a *Actor) Movement() types.DistanceFeet           { return a.BaseMoveSpd }
func (a *Actor) TurnBudget() types.TurnBudget           { return a.Budget }
func (a *Actor) ProficiencyBonus() int                  { return a.Prof }
func (a *Actor) HasEffect(e types.EffectType) bool      { return a.Effs.Has(e) }
func (a *Actor) HasAnyEffect(e []types.EffectType) bool { return a.Effs.HasAny(e) }
func (a *Actor) Effects() []*types.Effect {
	if a.Effs == nil {
		return nil
	}
	return a.Effs.All()
}
func (a *Actor) Hooks() []hooks.Feature { return a.Feats.Hooks() }

func (a *Actor) Equipment() types.ActorEquipment               { return a.Equip }
func (a *Actor) Inventory() types.Inventory                    { return a.Inv }
func (a *Actor) EquippedArmor() items.Armor                    { return a.Armor }
func (a *Actor) EquippedWeapon() items.Weapon                  { return a.Weapon }
func (a *Actor) EquippedShield() items.Shield                  { return a.Shield }
func (a *Actor) Groups() []faction.Group                       { return a.FactionGroups }
func (a *Actor) GetResource(types.ResourceKey) *types.Resource { return a.Resource }
func (a *Actor) GrantHeroicInspiration()                       {}

func (a *Actor) ClassLevel(k types.ClassKey) int {
	if a.Classes == nil {
		return 0
	}
	return a.Classes[k]
}

func (a *Actor) SpellSlotsRemaining() [10]int { return a.SpellSlots }

func (a *Actor) PreparedSpells() []types.SpellKey { return a.PreparedSpellsList }

func (a *Actor) TotalLevel() int {
	total := 0
	for _, l := range a.Classes {
		total += l
	}
	return total
}

func (a *Actor) SpellClass(key types.SpellKey) ([]types.ClassKey, bool) {
	if c, ok := a.SpellClasses[key]; ok {
		return []types.ClassKey{c}, true
	}
	return nil, false
}

// Modifier returns the D&D ability modifier for a raw score: (score-10)/2.
func (a *Actor) Modifier(score int) int { return (score - 10) / 2 }

// With* builders mutate and return the receiver for chaining.
func (a *Actor) WithArmor(s items.Armor) *Actor {
	a.Armor = s
	return a
}

// With* builders mutate and return the receiver for chaining.
func (a *Actor) WithProfBonus(s int) *Actor {
	a.Prof = s
	return a
}

func (a *Actor) WithWeapon(s items.Weapon) *Actor {
	a.Weapon = s
	return a
}

func (a *Actor) WithStats(s types.Stats) *Actor {
	a.BaseStats = s
	return a
}

func (a *Actor) WithClasses(c map[types.ClassKey]int) *Actor {
	a.Classes = c
	return a
}

func (a *Actor) WithFeature(f hooks.Feature) *Actor {
	a.Feats.Add(f)
	return a
}

func (a *Actor) WithMovement(d types.DistanceFeet) *Actor {
	a.BaseMoveSpd = d
	return a
}

func (a *Actor) WithTurnBudget(b types.TurnBudget) *Actor {
	a.Budget = b
	return a
}

func (a *Actor) WithGroups(groups ...faction.Group) *Actor {
	a.FactionGroups = groups
	return a
}

func (a *Actor) WithSpellSlots(slots [10]int) *Actor {
	a.SpellSlots = slots
	return a
}

func (a *Actor) WithProfs(profs types.Tags) *Actor {
	a.Profs = profs
	return a
}

func (a *Actor) WithPreparedSpells(keys ...types.SpellKey) *Actor {
	a.PreparedSpellsList = append(a.PreparedSpellsList, keys...)
	return a
}

func (a *Actor) WithSpellClass(key types.SpellKey, class types.ClassKey) *Actor {
	if a.SpellClasses == nil {
		a.SpellClasses = make(map[types.SpellKey]types.ClassKey)
	}
	a.SpellClasses[key] = class
	return a
}

func (a *Actor) WithResource(r types.Resource) *Actor {
	a.Resource = &r
	return a
}
