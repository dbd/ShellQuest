package rules

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Actor interface {
	Stats() types.Stats
	Features() feature.Manager
	Effects() effect.Manager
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

func AC(actor Actor) int {
	ac := 10
	ac += actor.Stats().Modifier(types.Dexterity)
	return ac
}

func Modifier(actor Actor, stat types.Stat) int {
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

func IsHostile(source, target Actor) bool {
	// stub for now, will have to add faction system and check effects later
	return true
}
