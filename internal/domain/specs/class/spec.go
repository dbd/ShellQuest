package class

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type LevelGrant struct {
	Level         int
	GrantFeatures []types.FeatureKey
	GrantSpells   []types.SpellKey
}

type ClassSpec struct {
	Key            types.ClassKey
	Name           string
	HitDie         dice.Die
	PrimaryAbility string

	// Deterministic level plan
	Progression []LevelGrant
}
