package background

import "github.com/dbd/ShellQuest/internal/domain/types"

type BackgroundSpec struct {
	Key                   types.BackgroundKey
	Name                  string
	EligibleStats         []types.Stat       // 3 stats eligible for ASI (+2/+1 or +1/+1/+1)
	GrantFeatures         []types.FeatureKey // the specified Origin feat
	Proficiencies         types.Tags         // fixed skill + tool proficiencies
	EligibleProficiencies types.Tags         // proficiencies where player picks one
}
