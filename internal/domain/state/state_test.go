package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

func TestState_AddActor_Success(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 10, "maxHp": 10})
	if err := s.AddActor(actor); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if _, ok := s.Actor(1); !ok {
		t.Error("expected actor in state")
	}
}

func TestState_AddActor_Duplicate(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 10, "maxHp": 10})
	_ = s.AddActor(actor)
	if err := s.AddActor(actor); err == nil {
		t.Error("expected error for duplicate actor ID")
	}
}

func TestState_Actor_NotFound(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if _, ok := s.Actor(types.ActorID(99)); ok {
		t.Error("expected not found for unknown actor ID")
	}
}
