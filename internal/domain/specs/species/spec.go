package species

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type LevelGrant struct {
	Level         int
	GrantFeatures []types.FeatureKey
}

type SpeciesSpec struct {
	// Generic
	Key       types.SpeciesKey
	Type      types.SpeciesType
	Size      types.Size // This needs to be added to types/species.go
	Name      string
	Speed     types.DistanceFeet
	Languages []types.Language

	// Creatures
	AC              int
	CR              float64
	Stats           types.Stats
	InitiativeBonus int
	HP              dice.Dice
	Alignment       types.Alignment

	// "traits" per the SRD but Features by domain nomenclature
	Features []LevelGrant
}
