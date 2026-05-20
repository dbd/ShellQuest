package species

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ElfHigh() SpeciesSpec {
	return SpeciesSpec{
		Key:   types.SpeciesElfHigh,
		Type:  types.SpeciesTypeHumanoid,
		Size:  types.SizeMedium,
		Name:  "Elf (High Elf)",
		Speed: 30,
		Languages: []types.Language{
			types.LanaguageCommon,
			types.LanaguageElvish,
		},
		Stats: types.Stats{
			Str: 10, Dex: 14, Con: 10,
			Int: 14, Wis: 11, Cha: 14,
		},
		HP:        dice.Dice{8},
		AC:        12,
		CR:        0,
		Alignment: types.AlignmentChaoticGood,
		Features: []LevelGrant{
			{Level: 1, GrantFeatures: []types.FeatureKey{types.FeatureFeyAncestry}},
		},
	}
}
