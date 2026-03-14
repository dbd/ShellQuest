package class_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestBarbarian(t *testing.T) {
	spec := class.Barbarian()

	if spec.Key != types.ClassBarbarian {
		t.Errorf("key: expected ClassBarbarian, got %v", spec.Key)
	}
	if spec.Name != "Barbarian" {
		t.Errorf("name: expected Barbarian, got %q", spec.Name)
	}
	if spec.HitDie != dice.D12 {
		t.Errorf("hit die: expected D12, got %v", spec.HitDie)
	}
	if spec.PrimaryAbility != "STR" {
		t.Errorf("primary ability: expected STR, got %q", spec.PrimaryAbility)
	}
	if len(spec.Progression) == 0 {
		t.Fatal("expected non-empty Progression")
	}

	// Level 1 grants Rage and UnarmoredDefense
	lvl1 := spec.Progression[0]
	if lvl1.Level != 1 {
		t.Errorf("progression[0].Level: expected 1, got %d", lvl1.Level)
	}
	hasRage := false
	for _, k := range lvl1.GrantFeatures {
		if k == types.FeatureRage {
			hasRage = true
		}
	}
	if !hasRage {
		t.Error("expected FeatureRage in level 1 grants")
	}
}
