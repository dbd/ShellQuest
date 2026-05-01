package levelOne

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func MagicMissile() spell.SpellSpec {
	return spell.SpellSpec{
		Level:        1,
		Key:          types.SpellMagicMissile,
		Name:         "Magic Missile",
		Description:  "Strike a target of your choice with 1d4 dart. 3 darts at level 1.",
		Cost:         types.CostAction,
		DamageDice:   dice.Dice{dice.D4},
		BaseDamage:   1,
		DamageType:   types.DamageForce,
		Duration:     types.DurationInstaneous,
		DirectDamage: true,
		CastTime:     types.DurationInstaneous,
		School:       types.SpellSchoolEvocation,
		Tags:         types.Tags{types.DamageForce: struct{}{}, types.AttackRanged: struct{}{}},
		Scaling: types.Scaling{
			BySpellLevel: true,
			TargetPerLevel: [10]int{
				0: 0,
				1: 3,
				2: 4,
				3: 5,
				4: 6,
				5: 7,
				6: 8,
				7: 9,
				8: 10,
				9: 11,
			},
		},
		TargetingSpec: targeting.TargetSpec{
			Mode:        targeting.TargetMultiActor,
			RangeNormal: types.DistanceFeet(120).Tiles(),
			RangeLong:   types.DistanceFeet(120).Tiles(),
			RequiresLOS: true,
			Filter:      targeting.FilterHostile,
		},
	}
}
