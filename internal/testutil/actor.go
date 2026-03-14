// Package testutil provides test helpers for domain package tests.
package testutil

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func NewMockActor(id types.ActorID) *Actor {
	return &Actor{
		ActorID: id,
		Feats:   feature.NewManager(),
		Effs:    effect.NewManager(),
	}
}

// Actor is a configurable stub satisfying types.Combatant and the interfaces
// required by resolve.Combatant and rules.TurnActor. Use With* methods to
// configure fields; do not define local wrapper types in individual tests.
type Actor struct {
	ActorID                    types.ActorID
	BaseStats                  types.Stats
	HP                         int
	MaxHP                      int
	Classes                    map[types.ClassKey]int
	Feats                      feature.Manager
	Effs                       effect.Manager
	BaseMoveSpd                types.DistanceFeet
	Budget                     types.TurnBudget
	Equip                      types.ActorEquipment
	Inv                        types.Inventory
	Armor                      items.Armor
	Weapon                     items.Weapon
	beforeAttackHooks          []hooks.BeforeAttack
	onHitHooks                 []hooks.OnHit
	beforeDamageHooks          []hooks.BeforeDamage
	modifyAttackingDamageHooks []hooks.ModifyAttackingDamage
	modifyIncomingDamageHooks  []hooks.ModifyIncomingDamage
	afterDamageHooks           []hooks.AfterDamage
	activatableHooks           []hooks.Activatable
}

func (a *Actor) ID() types.ActorID            { return a.ActorID }
func (a *Actor) IsDead() bool                 { return a.HP <= 0 }
func (a *Actor) Stats() types.Stats           { return a.BaseStats }
func (a *Actor) Features() feature.Manager    { return a.Feats }
func (a *Actor) Effects() effect.Manager      { return a.Effs }
func (a *Actor) Movement() types.DistanceFeet { return a.BaseMoveSpd }
func (a *Actor) BaseMove() types.DistanceFeet { return a.BaseMoveSpd }
func (a *Actor) TurnBudget() types.TurnBudget { return a.Budget }

func (a *Actor) Equipment() types.ActorEquipment         { return a.Equip }
func (a *Actor) Inventory() types.Inventory              { return a.Inv }
func (a *Actor) EquippedArmor() items.Armor              { return a.Armor }
func (a *Actor) EquippedWeapon() items.Weapon            { return a.Weapon }
func (a *Actor) BeforeAttackHooks() []hooks.BeforeAttack { return a.Feats.BeforeAttackHooks() }
func (a *Actor) OnHitHooks() []hooks.OnHit               { return a.Feats.OnHitHooks() }
func (a *Actor) BeforeDamageHooks() []hooks.BeforeDamage { return a.Feats.BeforeDamageHooks() }
func (a *Actor) ActivatablesHooks() []hooks.Activatable  { return a.Feats.ActivatablesHooks() }
func (a *Actor) ModifyAttackingDamageHooks() []hooks.ModifyAttackingDamage {
	return a.Feats.ModifyAttackingDamageHooks()
}
func (a *Actor) ModifyIncomingDamageHooks() []hooks.ModifyIncomingDamage {
	return a.Feats.ModifyIncomingDamageHooks()
}
func (a *Actor) AfterDamageHooks() []hooks.AfterDamage { return a.Feats.AfterDamageHooks() }

func (a *Actor) ClassLevel(k types.ClassKey) int {
	if a.Classes == nil {
		return 0
	}
	return a.Classes[k]
}

// Modifier returns the D&D ability modifier for a raw score: (score-10)/2.
func (a *Actor) Modifier(score int) int { return (score - 10) / 2 }

// With* builders mutate and return the receiver for chaining.
func (a *Actor) WithArmor(s items.Armor) *Actor {
	a.Armor = s
	return a
}

func (a *Actor) WithWeapon(s items.Armor) *Actor {
	a.Armor = s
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

func (a *Actor) WithFeature(f feature.Feature) *Actor {
	a.Feats.Add(f)
	a.Feats.Rebuild()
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
