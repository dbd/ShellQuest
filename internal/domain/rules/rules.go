package rules

import (
	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

var (
	ActionBlockingEffects = []types.EffectType{
		types.EffectIncapacitated,
		types.EffectParalyzed,
		types.EffectStunned,
		types.EffectUnconscious,
	}
	MovementBlockingEffects = []types.EffectType{
		types.EffectGrappled,
		types.EffectRestrained,
	}
)

type Actor interface {
	Stats() types.Stats
}

type TurnActor interface {
	TurnBudget() types.TurnBudget
	HasAnyEffect(e []types.EffectType) bool
}

type Mover interface {
	TurnActor
	Movement() types.DistanceFeet
}

type Equipper interface {
	EquippedArmor() items.Armor
	EquippedWeapon() items.Weapon
	EquippedShield() items.Shield
	Stats() types.Stats
}

type Stater interface {
	Stats() types.Stats
	ProficiencyBonus() int
}

type Factioner interface {
	ID() types.ActorID
	Groups() []faction.Group
}

type Reactor interface {
	TurnBudget() types.TurnBudget
	HasEffect(e types.EffectType) bool
	HasAnyEffect(e []types.EffectType) bool
}

type ReactionCtx struct {
	Trigger          types.ReactionTrigger
	InitiatorPos     types.Pos
	InitiatorFromPos types.Pos
	ReactorPos       types.Pos
	Range            types.DistanceFeet
	RequiresLOS      bool
	Sink             trace.Sink
}

type ArmorClassCtx struct {
	HasArmor  bool
	HasShield bool
	Stats     types.Stats
	Base      int
	AC        int
	Bonus     int
}

func AC(actor Equipper, actx ArmorClassCtx) int {
	if actx.AC > 0 {
		return actx.AC
	}
	var base int
	if actx.Base > 0 {
		base = actx.Base
	} else {
		base = 10
	}
	if actor.EquippedArmor() != nil {
		base = actor.EquippedArmor().AC()
	}
	base += actx.Bonus
	ac := base
	ac += actor.Stats().Modifier(types.Dexterity)
	return ac
}

func CanReact(attacker, reactor Reactor, ctx ReactionCtx) bool {
	switch ctx.Trigger {
	case types.TriggerAfterMove:
		if reactor.HasEffect(types.EffectDisengaged) {
			if ctx.Sink != nil {
				ctx.Sink.Emit(&trace.EventRaw{Name: "reacter is disengaged"})
			}
			return false
		}
		if ctx.InitiatorFromPos.IsAdjacent8(ctx.ReactorPos) && !ctx.InitiatorPos.IsAdjacent8(ctx.ReactorPos) {
			if ctx.Sink != nil {
				ctx.Sink.Emit(&trace.EventRaw{Name: "initiator is moving away"})
			}
			return HasReaction(reactor)
		}
	}
	return false
}

func AttackBonus(actor Stater, tags types.Tags, proficient bool) int {
	str := actor.Stats().Modifier(types.Strength)
	dex := actor.Stats().Modifier(types.Dexterity)
	res := str
	if tags.Has(types.WeaponFinesse) && dex > str {
		res = dex
	}
	if tags.Has(types.AttackRanged) {
		res = dex
	}
	if proficient {
		res += actor.ProficiencyBonus()
	}
	return res
}

func Modifier(actor Stater, stat types.Stat) int {
	return actor.Stats().Modifier(stat)
}

func MaxMovement(actor Mover) types.DistanceFeet {
	return actor.Movement()
}

func MaxActions(actor TurnActor) int {
	return 1
}

func MaxAttacks(actor TurnActor) int {
	return 1
}

func HasAction(actor TurnActor) bool {
	return !actor.HasAnyEffect(ActionBlockingEffects) && MaxActions(actor) >= actor.TurnBudget().ActionsUsed+1
}

func HasAttack(actor TurnActor) bool {
	return !actor.HasAnyEffect(ActionBlockingEffects) && MaxAttacks(actor) >= actor.TurnBudget().AttacksUsed+1
}

func HasBonusAct(actor TurnActor) bool {
	return !actor.HasAnyEffect(ActionBlockingEffects) && !actor.TurnBudget().BonusActionUsed
}

func HasReaction(actor TurnActor) bool {
	return !actor.HasAnyEffect(ActionBlockingEffects) && !actor.TurnBudget().ReactionUsed
}

func HasMovement(actor Mover) bool {
	return !actor.HasAnyEffect(ActionBlockingEffects) && !actor.HasAnyEffect(MovementBlockingEffects) && MaxMovement(actor).Tiles() >= actor.TurnBudget().MovementUsed+types.DistanceTiles(1)
}

func RelationBetween(source, target Factioner) targeting.Relation {
	if source.ID() == target.ID() {
		return targeting.RelationSelf
	}
	for _, g := range source.Groups() {
		if g.IsHostileTo(target.Groups()) {
			return targeting.RelationHostile
		}
	}
	return targeting.RelationNeutral
}

func IsHostile(source, target Factioner) bool {
	return RelationBetween(source, target) == targeting.RelationHostile
}
