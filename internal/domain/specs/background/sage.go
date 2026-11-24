package background

import "github.com/dbd/ShellQuest/internal/domain/types"

func Sage() BackgroundSpec {
	return BackgroundSpec{
		Key:  types.BackgroundSage,
		Name: "Sage",
		EligibleStats: []types.Stat{
			types.Constitution,
			types.Intelligence,
			types.Wisdom,
		},
		// GrantFeatures: []types.FeatureKey{types.FeatureMagicInitiateWizard},
		Proficiencies: types.Tags{
			types.SkillArcana:              true,
			types.SkillHistory:             true,
			types.ToolCalligrapherSupplies: true,
		},
	}
}
