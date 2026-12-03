package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

func TestNewState_Empty(t *testing.T) {
	f := &Factory{}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if s.Actors == nil {
		t.Error("expected Actors map initialized")
	}
}

func TestNewState_WithFeatureRegistry(t *testing.T) {
	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f := &Factory{FeatureRegistry: reg}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if s.Actors == nil {
		t.Error("expected Actors map initialized")
	}
}

func TestNewState_Empty_MissingWorld(t *testing.T) {
	f := &Factory{}
	_, err := f.NewState(StateConfig{})
	if err == nil {
		t.Fatal("expected error missing world")
	}
}
