package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestNewActor_AutoID(t *testing.T) {
	f := &Factory{}
	// ActorID=0 triggers auto-generate.
	actor, err := f.NewActor(map[string]any{"hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if actor.ID() == 0 {
		t.Error("expected non-zero auto-generated ID")
	}
}

func TestNewActor_ExplicitID(t *testing.T) {
	f := &Factory{}
	actor, err := f.NewActor(map[string]any{"id": uint64(5), "hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if actor.ID() != types.ActorID(5) {
		t.Errorf("expected ID=5, got %d", actor.ID())
	}
}
