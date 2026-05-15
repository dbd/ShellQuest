package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestWizard(t *testing.T) {
	spec := Wizard()

	if spec.Key != types.ClassWizard {
		t.Errorf("key: want ClassWizard, got %v", spec.Key)
	}
	if spec.Name != "Wizard" {
		t.Errorf("name: want %q, got %q", "Wizard", spec.Name)
	}
	if spec.HitDie != dice.D6 {
		t.Errorf("hitDie: want D6, got %v", spec.HitDie)
	}
	if spec.PrimaryAbility != types.Intelligence {
		t.Errorf("primaryAbility: want Intelligence, got %v", spec.PrimaryAbility)
	}

	if spec.SpellcastingProfile.Proficiency != types.FullCaster {
		t.Errorf("spellcastingProfile.Proficiency: want FullCaster, got %v", spec.SpellcastingProfile.Proficiency)
	}
	if spec.SpellcastingProfile.Ability != types.Intelligence {
		t.Errorf("spellcastingProfile.Ability: want Intelligence, got %v", spec.SpellcastingProfile.Ability)
	}

	for _, tag := range []types.Tag{
		types.WeaponCategorySimple,
		types.SavingThrowIntelligence,
		types.SavingThrowWisdom,
	} {
		if !spec.GrantedProficiency.Has(tag) {
			t.Errorf("grantedProficiency: missing %v", tag)
		}
	}

	if len(spec.EligibleSpells) == 0 {
		t.Fatal("eligibleSpells: want non-empty")
	}
	if _, ok := spec.EligibleSpells[0]; !ok {
		t.Error("eligibleSpells: missing cantrip list (level 0)")
	}
	if _, ok := spec.EligibleSpells[1]; !ok {
		t.Error("eligibleSpells: missing level 1 spell list")
	}

	if len(spec.Progression) == 0 {
		t.Fatal("progression: want non-empty")
	}
	lvl1 := spec.Progression[0]
	if lvl1.Level != 1 {
		t.Errorf("progression[0].Level: want 1, got %d", lvl1.Level)
	}
	hasFeature := func(key types.FeatureKey) bool {
		for _, k := range lvl1.GrantFeatures {
			if k == key {
				return true
			}
		}
		return false
	}
	if !hasFeature(types.FeatureArcaneRecovery) {
		t.Error("progression level 1: missing FeatureArcaneRecovery")
	}
	if lvl1.SpellcastingProgression.Cantrips == 0 {
		t.Error("progression level 1: want non-zero Cantrips")
	}
	if lvl1.SpellcastingProgression.PreparedSpells == 0 {
		t.Error("progression level 1: want non-zero PreparedSpells")
	}
}
