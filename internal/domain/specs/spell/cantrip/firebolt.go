package cantrip

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func FireBolt() spell.SpellSpec {
	return spell.SpellSpec{
		Level:       0,
		Key:         types.SpellFireBolt,
		Name:        "Fire Bolt",
		Description: "Hurl a ball of fire doing 1d10 fire damage.",
		Cost:        types.CostAction,
		DamageDice:  dice.Dice{dice.D10},
		DamageType:  types.DamageFire,
		Duration:    types.DurationInstaneous,
		AttackRoll:  true,
		CastTime:    types.DurationInstaneous,
		School:      types.SpellSchoolEvocation,
		Tags:        types.Tags{types.DamageFire: struct{}{}, types.AttackRanged: struct{}{}},
		Scaling: types.Scaling{
			ByCasterLevel: true,
			DicePerCasterLevel: [21]dice.Dice{
				0:  {},
				1:  {},
				2:  {},
				3:  {},
				4:  {},
				5:  {dice.D10},
				6:  {dice.D10},
				7:  {dice.D10},
				8:  {dice.D10},
				9:  {dice.D10},
				10: {dice.D10},
				11: {dice.D10, dice.D10},
				12: {dice.D10, dice.D10},
				13: {dice.D10, dice.D10},
				14: {dice.D10, dice.D10},
				15: {dice.D10, dice.D10},
				16: {dice.D10, dice.D10},
				17: {dice.D10, dice.D10, dice.D10},
				18: {dice.D10, dice.D10, dice.D10},
				19: {dice.D10, dice.D10, dice.D10},
				20: {dice.D10, dice.D10, dice.D10},
			},
		},
		TargetingSpec: targeting.TargetSpec{
			Mode:        targeting.TargetActor,
			RangeNormal: types.DistanceFeet(120).Tiles(),
			RangeLong:   types.DistanceFeet(120).Tiles(),
			RequiresLOS: false,
			Filter:      targeting.FilterHostile,
		},
	}
}
