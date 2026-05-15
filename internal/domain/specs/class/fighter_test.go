package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestFighter(t *testing.T) {
	spec := Fighter()

	if spec.Key != types.ClassFighter {
		t.Errorf("key: want ClassFighter, got %v", spec.Key)
	}
	if spec.Name != "Fighter" {
		t.Errorf("name: want %q, got %q", "Fighter", spec.Name)
	}
	if spec.HitDie != dice.D10 {
		t.Errorf("hitDie: want D10, got %v", spec.HitDie)
	}
	if spec.PrimaryAbility != types.Strength {
		t.Errorf("primaryAbility: want Strength, got %v", spec.PrimaryAbility)
	}

	for _, tag := range []types.Tag{
		types.WeaponCategorySimple,
		types.WeaponCategoryMartial,
		types.ArmorCategoryLight,
		types.ArmorCategoryMedium,
		types.ArmorCategoryHeavy,
		types.SavingThrowStrength,
		types.SavingThrowConstitution,
	} {
		if !spec.GrantedProficiency.Has(tag) {
			t.Errorf("grantedProficiency: missing %v", tag)
		}
	}

	if len(spec.Progression) == 0 {
		t.Fatal("progression: want non-empty")
	}
	if spec.Progression[0].Level != 1 {
		t.Errorf("progression[0].Level: want 1, got %d", spec.Progression[0].Level)
	}

	hasFeature := func(key types.FeatureKey) bool {
		for _, g := range spec.Progression {
			for _, k := range g.GrantFeatures {
				if k == key {
					return true
				}
			}
		}
		return false
	}
	for _, want := range []types.FeatureKey{types.FeatureSecondWind, types.FeatureActionSurge} {
		if !hasFeature(want) {
			t.Errorf("progression: missing feature %v", want)
		}
	}
}
