package class

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type LevelGrant struct {
	Level                   int
	GrantFeatures           []types.FeatureKey
	SpellcastingProgression types.SpellcastingProgression
}

type ClassSpec struct {
	Key                types.ClassKey
	Name               string
	HitDie             dice.Die
	PrimaryAbility     types.Stat
	Resources          []types.ResourceKey
	GrantedProficiency types.Tags

	// Deterministic level plan
	Progression         []LevelGrant
	SpellcastingProfile types.SpellcastingProfile
	EligibleSpells      map[int][]types.SpellKey
}
