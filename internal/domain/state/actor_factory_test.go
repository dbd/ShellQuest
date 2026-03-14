package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestNewActor_AutoID(t *testing.T) {
	f := &Factory{}
	// ActorID=0 triggers auto-generate.
	actor, err := f.NewActor(ActorConfig{ActorID: 0, Hp: 10, Maxhp: 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if actor.ID() == 0 {
		t.Error("expected non-zero auto-generated ID")
	}
}

func TestNewActor_ExplicitID(t *testing.T) {
	f := &Factory{}
	actor, err := f.NewActor(ActorConfig{ActorID: types.ActorID(5), Hp: 10, Maxhp: 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if actor.ID() != 5 {
		t.Errorf("expected ID=5, got %d", actor.ID())
	}
}
