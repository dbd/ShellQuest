package fixtures

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/species"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Human() species.SpeciesSpec {
	return species.SpeciesSpec{
		Key:       types.SpeciesHuman,
		Type:      types.SpeciesTypeHumanoid,
		Size:      types.SizeMedium,
		Name:      "Human",
		Speed:     30,
		Languages: []types.Language{types.LanaguageCommon},
		Stats:     types.DefaultStats(),
		HP:        dice.Dice{8},
		AC:        10,
		CR:        0,
		Alignment: types.AlignmentNeutral,
		Features: []species.LevelGrant{
			{Level: 1, GrantFeatures: []types.FeatureKey{types.FeatureResourceful}},
		},
	}
}
