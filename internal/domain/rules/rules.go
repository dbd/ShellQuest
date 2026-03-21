package rules

import (
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Actor interface {
	Stats() types.Stats
}

type TurnActor interface {
	Actor
	TurnBudget() types.TurnBudget
	Movement() types.DistanceFeet
}

type Mover interface {
	Actor
	Movement() types.DistanceFeet
}

type Equipper interface {
	EquippedArmor() items.Armor
	EquippedWeapon() items.Weapon
	Stats() types.Stats
}

type Stater interface {
	Stats() types.Stats
}

type Factioner interface {
}

type Reactor interface {
	TurnBudget() types.TurnBudget
	Effects() []*types.Effect
}

func CanReact(attacker, reactor Reactor) bool {
	if reactor.TurnBudget().ReactionUsed {
		return false
	}
	return true
}

func AC(actor Equipper) int {
	base := 10
	if actor.EquippedArmor() != nil {
		base = actor.EquippedArmor().AC()
	}
	ac := base
	ac += actor.Stats().Modifier(types.Dexterity)
	return ac
}

func Modifier(actor Stater, stat types.Stat) int {
	return actor.Stats().Modifier(stat)
}

func MaxMovement(actor Mover) types.DistanceFeet {
	return actor.Movement()
}

func MaxActions(actor Actor) int {
	return 1
}

func MaxAttacks(actor Actor) int {
	return 1
}

func CanAct(actor TurnActor) bool {
	return MaxActions(actor) >= actor.TurnBudget().ActionsUsed+1
}

func CanAttack(actor TurnActor) bool {
	return MaxAttacks(actor) >= actor.TurnBudget().AttacksUsed+1
}

func CanBonusAct(actor TurnActor) bool {
	return !actor.TurnBudget().BonusActionUsed
}

func CanReact(actor TurnActor) bool {
	return !actor.TurnBudget().ReactionUsed
}

func CanUseMovement(actor TurnActor) bool {
	return MaxMovement(actor).Tiles() >= actor.TurnBudget().MovementUsed+types.DistanceTiles(1)
}

func IsHostile(source, target Factioner) bool {
	// stub for now, will have to add faction system and check effects later
	return true
}
