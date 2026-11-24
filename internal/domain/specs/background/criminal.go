package background

import "github.com/dbd/ShellQuest/internal/domain/types"

func Criminal() BackgroundSpec {
	return BackgroundSpec{
		Key:  types.BackgroundCriminal,
		Name: "Criminal",
		EligibleStats: []types.Stat{
			types.Dexterity,
			types.Constitution,
			types.Intelligence,
		},
		// GrantFeatures: []types.FeatureKey{types.FeatureAlert},
		Proficiencies: types.Tags{
			types.SkillSleightOfHand: true,
			types.SkillStealth:       true,
			types.ToolThievesTools:   true,
		},
	}
}
