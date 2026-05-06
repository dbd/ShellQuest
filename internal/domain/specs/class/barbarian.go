package class

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Barbarian() ClassSpec {
	return ClassSpec{
		Key:            types.ClassBarbarian,
		Name:           "Barbarian",
		HitDie:         dice.D12,
		PrimaryAbility: types.Strength,
		Resources:      []types.ResourceKey{types.ResourceRage},
		Progression: []LevelGrant{
			{
				Level: 1,
				GrantFeatures: []types.FeatureKey{
					types.FeatureRage,
					types.FeatureUnarmoredDefense,
				},
			},
			{
				Level: 2,
				GrantFeatures: []types.FeatureKey{
					types.FeatureRecklessAttack,
					types.FeatureDangerSense,
				},
			},
			{
				Level: 3,
				GrantFeatures: []types.FeatureKey{
					types.FeatureBarbarianSubclass, // you’ll replace this with an actual chosen subclass feature set
				},
			},
		},
	}
}
