package class

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func Lookup(key types.ClassKey) (ClassSpec, bool) {
	switch key {
	case types.ClassBarbarian:
		return Barbarian(), true
	case types.ClassWizard:
		return Wizard(), true
	default:
		return ClassSpec{}, false
	}
}

type LevelGrant struct {
	Level                   int
	GrantFeatures           []types.FeatureKey
	SpellcastingProgression types.SpellcastingProgression
}

type ClassSpec struct {
	Key            types.ClassKey
	Name           string
	HitDie         dice.Die
	PrimaryAbility types.Stat
	Resources      []types.ResourceKey

	// Deterministic level plan
	Progression         []LevelGrant
	SpellcastingProfile types.SpellcastingProfile
	EligibleSpells      map[int][]types.SpellKey
}
