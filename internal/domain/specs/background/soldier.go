package background

import "github.com/dbd/ShellQuest/internal/domain/types"

func Soldier() BackgroundSpec {
	return BackgroundSpec{
		Key:  types.BackgroundSoldier,
		Name: "Soldier",
		EligibleStats: []types.Stat{
			types.Strength,
			types.Dexterity,
			types.Constitution,
		},
		// GrantFeatures: []types.FeatureKey{types.FeatureSavageAttacker},
		Proficiencies: types.Tags{
			types.SkillAthletics:    true,
			types.SkillIntimidation: true,
		},
		EligibleProficiencies: types.Tags{
			types.ToolDiceSet:            true,
			types.ToolDragonchessSet:     true,
			types.ToolPlayingCardSet:     true,
			types.ToolThreeDragonAnteSet: true,
		},
	}
}
