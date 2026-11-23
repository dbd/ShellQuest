package feature_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	"github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/feature/species"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestRegisterAll_Succeeds(t *testing.T) {
	r := feature.NewRegistry()
	if err := feature.RegisterAll(r); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
}

func TestRegisterAll_FactoryWorks(t *testing.T) {
	r := feature.NewRegistry()
	if err := feature.RegisterAll(r); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f, err := r.NewWithParams(types.FeatureOpportunityAttack, nil, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams(OpportunityAttack): %v", err)
	}
	if f == nil {
		t.Error("expected non-nil feature")
	}
}

func TestRegistryReturnsDistinctInstances(t *testing.T) {
	r := feature.NewRegistry()
	for name, register := range map[string]func(*feature.Registry) error{
		"class":   class.RegisterAll,
		"species": species.RegisterAll,
		"effects": effects.RegisterAll,
	} {
		if err := register(r); err != nil {
			t.Fatalf("%s.RegisterAll: %v", name, err)
		}
	}

	keys := []types.FeatureKey{
		types.FeatureRage,
		types.FeatureRecklessAttack,
		types.FeatureUnarmoredDefense,
		types.FeatureSecondWind,
		types.FeatureTacticalMind,
		types.FeatureActionSurge,
		types.FeatureLucky,
		types.FeatureFeyAncestry,
		types.FeatureResourceful,
		types.FeatureRaging,
		types.FeatureRecklessAttacking,
		types.FeatureConcentrating,
	}
	ctx := feature.Ctx{OwnerID: 1}
	for _, key := range keys {
		a, err := r.NewWithParams(key, nil, ctx)
		if err != nil {
			t.Fatalf("NewWithParams(%v) first: %v", key, err)
		}
		b, err := r.NewWithParams(key, nil, ctx)
		if err != nil {
			t.Fatalf("NewWithParams(%v) second: %v", key, err)
		}
		if a == b {
			t.Errorf("%v: factory returned the same instance twice", key)
		}
		if a.ID() == b.ID() {
			t.Errorf("%v: instances share ID %v", key, a.ID())
		}
	}
}

func TestRegisterAll_DuplicateIsError(t *testing.T) {
	r := feature.NewRegistry()
	if err := feature.RegisterAll(r); err != nil {
		t.Fatalf("first RegisterAll: %v", err)
	}
	if err := feature.RegisterAll(r); err == nil {
		t.Error("expected error on duplicate registration")
	}
}
