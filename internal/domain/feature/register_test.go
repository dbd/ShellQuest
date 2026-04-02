package feature_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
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

func TestRegisterAll_DuplicateIsError(t *testing.T) {
	r := feature.NewRegistry()
	if err := feature.RegisterAll(r); err != nil {
		t.Fatalf("first RegisterAll: %v", err)
	}
	if err := feature.RegisterAll(r); err == nil {
		t.Error("expected error on duplicate registration")
	}
}
