package fixtures

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Barbarian() class.ClassSpec {
	return class.ClassSpec{
		Key:            types.ClassBarbarian,
		Name:           "Barbarian",
		HitDie:         dice.D12,
		PrimaryAbility: types.Strength,
		Resources:      []types.ResourceKey{types.ResourceRage},
		GrantedProficiency: types.Tags{
			types.WeaponCategorySimple:    true,
			types.WeaponCategoryMartial:   true,
			types.ArmorCategoryMedium:     true,
			types.ArmorCategoryLight:      true,
			types.SavingThrowConstitution: true,
			types.SavingThrowStrength:     true,
		},
		Progression: []class.LevelGrant{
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
					// types.FeatureDangerSense,
				},
			},
			{
				Level:         3,
				GrantFeatures: []types.FeatureKey{
					// types.FeatureBarbarianSubclass, // you’ll replace this with an actual chosen subclass feature set
				},
			},
			{
				Level: 4,
			},
			{
				Level:         5,
				GrantFeatures: []types.FeatureKey{types.FeatureExtraAttack},
			},
		},
	}
}
