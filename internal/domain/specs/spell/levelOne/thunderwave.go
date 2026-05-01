package levelOne

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Thunderwave() spell.SpellSpec {
	st := types.SavingThrow{
		Stat:       types.Constitution,
		HalfDamage: true,
	}
	m := spell.SpellMove{
		Direction: types.MoveAway,
		Distance:  types.DistanceFeet(10).Tiles(),
	}
	return spell.SpellSpec{
		Level:        1,
		Key:          types.SpellThunderwave,
		Name:         "Thunderwave",
		Description:  "Thunderwave pushing targets back and dealing 2d8 thunder damage.",
		Cost:         types.CostAction,
		DamageDice:   dice.Dice{dice.D8, dice.D8},
		DamageType:   types.DamageThunder,
		Duration:     types.DurationInstaneous,
		DirectDamage: true,
		CastTime:     types.DurationInstaneous,
		School:       types.SpellSchoolEvocation,
		Tags:         types.Tags{types.DamageThunder: struct{}{}},
		Scaling: types.Scaling{
			BySpellLevel: true,
			DicePerSpellLevel: [10]dice.Dice{
				0: {},
				1: {},
				2: dice.RepeatDie(dice.D8, 1),
				3: dice.RepeatDie(dice.D8, 2),
				4: dice.RepeatDie(dice.D8, 3),
				5: dice.RepeatDie(dice.D8, 4),
				6: dice.RepeatDie(dice.D8, 5),
				7: dice.RepeatDie(dice.D8, 6),
				8: dice.RepeatDie(dice.D8, 7),
				9: dice.RepeatDie(dice.D8, 8),
			},
		},
		TargetingSpec: targeting.TargetSpec{
			Mode:        targeting.TargetArea,
			RangeNormal: types.DistanceFeet(5).Tiles(),
			RangeLong:   types.DistanceFeet(5).Tiles(),
			Filter:      targeting.FilterAny,
			LOEExempt:   true,
			AreaSpec: types.AreaSpec{
				Shape:        types.AreaCube,
				CasterOrigin: true,
				Length:       types.DistanceFeet(15).Tiles(),
			},
		},
		SavingThrow:   &st,
		Move:          &m,
		ExcludeCaster: true,
	}
}
