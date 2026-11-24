package background

import "github.com/dbd/ShellQuest/internal/domain/types"

func Acolyte() BackgroundSpec {
	return BackgroundSpec{
		Key:  types.BackgroundAcolyte,
		Name: "Acolyte",
		EligibleStats: []types.Stat{
			types.Intelligence,
			types.Wisdom,
			types.Charisma,
		},
		// GrantFeatures: []types.FeatureKey{types.FeatureMagicInitiateCleric},
		Proficiencies: types.Tags{
			types.SkillInsight:             true,
			types.SkillReligion:            true,
			types.ToolCalligrapherSupplies: true,
		},
	}
}
