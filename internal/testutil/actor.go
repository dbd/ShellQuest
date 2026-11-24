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

// Actor is a configurable stub for tests in packages that state imports
// (feature/*, rules, roll, hooks), which therefore can't build a real
// state.Actor. Tests in resolve and above use dummies.Actor() instead. Use
// With* methods to configure fields; do not define local wrapper types in
// individual tests.
type Actor struct {
	ActorID       types.ActorID
	BaseStats     types.Stats
	HP            int
	MaxHP         int
	Prof          int
	Classes       map[types.ClassKey]int
	SpellSlots    [10]int
	Feats         *MockFeatureManager
	Effs          *MockEffectManager
	BaseMoveSpd   types.DistanceFeet
	Budget        types.TurnBudget
	Armor         items.Armor
	Weapon        items.Weapon
	Shield        items.Shield
	FactionGroups []faction.Group
	Resources     map[types.ResourceKey]*types.Resource
	Profs         types.Tags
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

func (a *Actor) EquippedArmor() items.Armor   { return a.Armor }
func (a *Actor) EquippedWeapon() items.Weapon { return a.Weapon }
func (a *Actor) EquippedShield() items.Shield { return a.Shield }
func (a *Actor) Groups() []faction.Group      { return a.FactionGroups }
func (a *Actor) GrantHeroicInspiration()      {}

// GetResource returns the pool for key, or nil when the actor has none.
func (a *Actor) GetResource(key types.ResourceKey) *types.Resource {
	return a.Resources[key]
}

func (a *Actor) ClassLevel(k types.ClassKey) int {
	if a.Classes == nil {
		return 0
	}
	return a.Classes[k]
}

func (a *Actor) SpellSlotsRemaining() [10]int { return a.SpellSlots }

// Modifier returns the D&D ability modifier for a raw score: (score-10)/2.
func (a *Actor) Modifier(score int) int { return (score - 10) / 2 }

// With* builders mutate and return the receiver for chaining.
func (a *Actor) WithArmor(s items.Armor) *Actor {
	a.Armor = s
	return a
}

func (a *Actor) WithProfBonus(s int) *Actor {
	a.Prof = s
	return a
}

func (a *Actor) WithStats(s types.Stats) *Actor {
	a.BaseStats = s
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

// WithResource sets the pool returned by GetResource(key).
func (a *Actor) WithResource(key types.ResourceKey, r types.Resource) *Actor {
	if a.Resources == nil {
		a.Resources = make(map[types.ResourceKey]*types.Resource)
	}
	a.Resources[key] = &r
	return a
}
