package state

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Actor struct {
	id   types.ActorID
	name string

	// Player stats before mods/bonuses
	baseStats types.Stats

	hp            int
	maxHp         int
	baseMoveSpeed types.DistanceFeet

	classes map[types.ClassKey]ClassProgress

	spellSlotState types.SpellSlotState

	actionEconomy types.TurnBudget

	features feature.Manager
	effects  effect.Manager

	allegiance types.Allegiance

	inventory types.Inventory
	equipment types.ActorEquipment
}

// Informational

func (a *Actor) ID() types.ActorID {
	return a.id
}

func (a *Actor) Name() string {
	return a.name
}

func (a *Actor) HP() int {
	return a.hp
}

func (a *Actor) MaxHP() int {
	return a.maxHp
}

func (a *Actor) HasFeature(f types.FeatureInstanceID) bool {
	return a.features.Has(f)
}

func (a *Actor) HasEffect(e types.EffectType) bool {
	return a.effects.Has(e)
}

func (a *Actor) Features() []feature.Feature {
	return a.features.All()
}

func (a *Actor) Effects() []*types.Effect {
	return a.effects.All()
}

func (a *Actor) IsDead() bool {
	return a.hp <= 0
}

func (a *Actor) Movement() types.DistanceFeet {
	return a.baseMoveSpeed
}

func (a *Actor) Stats() types.Stats {
	return a.baseStats
}

func (a *Actor) ClassLevel(class types.ClassKey) int {
	return a.classes[class].Level
}

func (a *Actor) SpellSlotsRemaining() [10]int {
	return a.spellSlotState.SlotsCurrent
}

func (a *Actor) TurnBudget() types.TurnBudget {
	return a.actionEconomy
}

func (a *Actor) Equipment() types.ActorEquipment {
	return a.equipment
}

func (a *Actor) Inventory() types.Inventory {
	return a.inventory
}

func (a *Actor) EquippedArmor() items.Armor {
	if a.equipment.Armor == nil {
		return nil
	}
	itm := a.inventory.GetItem(*a.equipment.Armor)
	if armor, ok := itm.(items.Armor); ok {
		return armor
	}
	return nil
}

func (a *Actor) EquippedWeapon() items.Weapon {
	if a.equipment.Weapon == nil {
		return nil
	}
	itm := a.inventory.GetItem(*a.equipment.Weapon)
	if weapon, ok := itm.(items.Weapon); ok {
		return weapon
	}
	return nil
}

func (a *Actor) BeforeActionHooks() []hooks.BeforeAction { return a.features.BeforeActionHooks() }
func (a *Actor) AfterActionHooks() []hooks.AfterAction   { return a.features.AfterActionHooks() }

func (a *Actor) BeforeAttackHooks() []hooks.BeforeAttack { return a.features.BeforeAttackHooks() }
func (a *Actor) OnHitHooks() []hooks.OnHit               { return a.features.OnHitHooks() }
func (a *Actor) ModifyAttackingDamageHooks() []hooks.ModifyAttackingDamage {
	return a.features.ModifyAttackingDamageHooks()
}
func (a *Actor) ModifyIncomingDamageHooks() []hooks.ModifyIncomingDamage {
	return a.features.ModifyIncomingDamageHooks()
}
func (a *Actor) BeforeDamageHooks() []hooks.BeforeDamage { return a.features.BeforeDamageHooks() }
func (a *Actor) AfterDamageHooks() []hooks.AfterDamage   { return a.features.AfterDamageHooks() }

func (a *Actor) OnTurnStartHooks() []hooks.OnTurnStart { return a.features.OnTurnStartHooks() }
func (a *Actor) OnTurnEndHooks() []hooks.OnTurnEnd     { return a.features.OnTurnEndHooks() }
func (a *Actor) ModifyTurnBudgetHooks() []hooks.ModifyTurnBudget {
	return a.features.ModifyTurnBudgetHooks()
}

func (a *Actor) BeforeTargetHooks() []hooks.BeforeTarget { return a.features.BeforeTargetHooks() }

func (a *Actor) ActivatablesHooks() []hooks.Activatable { return a.features.ActivatablesHooks() }
func (a *Actor) ReactionHooks() []hooks.Reaction        { return a.features.ReactionHooks() }

func (a *Actor) BeforeRollHooks() []hooks.BeforeRoll { return a.features.BeforeRollHooks() }
func (a *Actor) ModifyRollHooks() []hooks.ModifyRoll { return a.features.ModifyRollHooks() }
func (a *Actor) AfterRollHooks() []hooks.AfterRoll   { return a.features.AfterRollHooks() }

// Modifiers

func (a *Actor) applyDamage(amount int) {
	a.hp -= amount
}

func (a *Actor) addFeature(f feature.Feature) {
	a.features.Add(f)
}

func (a *Actor) removeFeature(f types.FeatureInstanceID) bool {
	return a.features.Remove(f)
}

func (a *Actor) addEffect(e types.Effect) {
	a.effects.Add(&e)
}

func (a *Actor) removeEffect(e types.EffectType) int {
	return a.effects.Remove(e)
}

func (a *Actor) tickEffects() []types.Effect {
	return a.effects.Tick()
}

func (a *Actor) useAction() {
	a.actionEconomy.ActionsUsed += 1
}

func (a *Actor) useAttack() {
	a.actionEconomy.AttacksUsed += 1
}

func (a *Actor) useBonusAction() {
	a.actionEconomy.BonusActionUsed = true
}

func (a *Actor) useReaction() {
	a.actionEconomy.ReactionUsed = true
}

func (a *Actor) useMovement(distance types.DistanceTiles) {
	a.actionEconomy.MovementUsed += distance
}
