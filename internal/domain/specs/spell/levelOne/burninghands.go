package levelOne

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func BurningHands() spell.SpellSpec {
	st := types.SavingThrow{
		Stat:       types.Dexterity,
		HalfDamage: true,
	}
	return spell.SpellSpec{
		Level:        1,
		Key:          types.SpellBurningHands,
		Name:         "Burning Hands",
		Description:  "15 foot cone dealing 3d6 fire damage",
		Cost:         types.CostAction,
		DamageDice:   dice.Dice{dice.D6, dice.D6, dice.D6},
		DamageType:   types.DamageFire,
		Duration:     types.DurationInstaneous,
		DirectDamage: true,
		CastTime:     types.DurationInstaneous,
		School:       types.SpellSchoolEvocation,
		Tags:         types.Tags{types.DamageFire: struct{}{}},
		Scaling: types.Scaling{
			BySpellLevel: true,
			DicePerSpellLevel: [10]dice.Dice{
				0: {},
				1: {},
				2: dice.RepeatDie(dice.D6, 1),
				3: dice.RepeatDie(dice.D6, 2),
				4: dice.RepeatDie(dice.D6, 3),
				5: dice.RepeatDie(dice.D6, 4),
				6: dice.RepeatDie(dice.D6, 5),
				7: dice.RepeatDie(dice.D6, 6),
				8: dice.RepeatDie(dice.D6, 7),
				9: dice.RepeatDie(dice.D6, 8),
			},
		},
		TargetingSpec: targeting.TargetSpec{
			Mode:        targeting.TargetArea,
			RangeNormal: types.DistanceFeet(5).Tiles(),
			RangeLong:   types.DistanceFeet(5).Tiles(),
			Filter:      targeting.FilterAny,
			AreaSpec: types.AreaSpec{
				Shape:  types.AreaCone,
				Length: types.DistanceFeet(15).Tiles(),
			},
		},
		SavingThrow:   &st,
		ExcludeCaster: true,
	}
}
