package class

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Fighter() ClassSpec {
	return ClassSpec{
		Key:            types.ClassFighter,
		Name:           "Fighter",
		HitDie:         dice.D10,
		PrimaryAbility: types.Strength,
		Resources:      []types.ResourceKey{types.ResourceSecondWind, types.ResourceActionSurge},
		GrantedProficiency: types.Tags{
			types.WeaponCategorySimple:    true,
			types.WeaponCategoryMartial:   true,
			types.ArmorCategoryHeavy:      true,
			types.ArmorCategoryMedium:     true,
			types.ArmorCategoryLight:      true,
			types.SavingThrowConstitution: true,
			types.SavingThrowStrength:     true,
		},
		Progression: []LevelGrant{
			{
				Level: 1,
				GrantFeatures: []types.FeatureKey{
					// types.FeatureFightingStyle,
					types.FeatureSecondWind,
					// types.FeatureWeaponMastery,
				},
			},
			{
				Level: 2,
				GrantFeatures: []types.FeatureKey{
					types.FeatureActionSurge,
					types.FeatureTacticalMind,
				},
			},
			{
				Level:         3,
				GrantFeatures: []types.FeatureKey{
					// types.FeatureFighterSubclass,
				},
			},
		},
	}
}
