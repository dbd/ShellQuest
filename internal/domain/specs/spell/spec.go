package spell

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type SpellSpec struct {
	Level           int // 0-9 | cantrip = 0
	Key             types.SpellKey
	Name            string
	Description     string
	Cost            types.ActionCost
	DamageDice      dice.Dice
	BaseDamage      int
	DamageType      types.DamageType
	Effect          types.EffectType
	Move            *SpellMove
	Concentration   bool
	CanRitualCast   bool
	Duration        types.Duration
	SavingThrow     *types.SavingThrow
	AttackRoll      bool
	DirectDamage    bool
	Healing         bool
	CastTime        types.Duration
	RitualCastTime  types.Duration
	School          types.SpellSchool
	Tags            types.Tags
	Scaling         types.Scaling
	TargetingSpec   targeting.TargetSpec
	ExcludeCaster   bool
	ReactionTrigger types.ReactionTrigger
}

type SpellMove struct {
	Direction types.MoveDirection
	Distance  types.DistanceTiles
	Teleport  bool
}
