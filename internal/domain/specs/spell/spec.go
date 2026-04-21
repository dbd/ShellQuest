package spell

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type SpellSpec struct {
	Level          int // 0-9 | cantrip = 0
	Key            types.SpellKey
	Name           string
	DamageDice     dice.Dice
	DamageType     types.DamageType
	Effect         types.EffectType
	Concentration  bool
	CanRitualCast  bool
	Duration       types.Duration
	SavingThrow    types.SavingThrow
	CastTime       types.Duration
	RitualCastTime types.Duration
	Melee          int
	Range          types.DistanceFeet
	SelfTarget     int
	RequiresLOS    bool
	Tags           types.Tags
	Scaling        types.Scaling
	TargetingSpec  targeting.TargetSpec
}
