package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
)

func TestCommandJoin_Type(t *testing.T) {
	c := game.CommandJoin{}
	if c.Type() != game.CommandTypeJoin {
		t.Errorf("expected CommandTypeJoin, got %v", c.Type())
	}
}

func TestCommandIntent_Type(t *testing.T) {
	c := game.CommandIntent{ActorID: types.ActorID(1)}
	if c.Type() != game.CommandTypeIntent {
		t.Errorf("expected CommandTypeIntent, got %v", c.Type())
	}
}

func TestCommandSave_Type(t *testing.T) {
	c := game.CommandSave{Path: "/tmp/save.json"}
	if c.Type() != game.CommandTypeSave {
		t.Errorf("expected CommandTypeSave, got %v", c.Type())
	}
}

func TestEventSnapshot_Type(t *testing.T) {
	e := game.EventSnapshot{}
	if e.Type() != game.EventTypeSnapshot {
		t.Errorf("expected EventTypeSnapshot, got %v", e.Type())
	}
}

func TestEventReaction_Type(t *testing.T) {
	e := game.EventReaction{}
	if e.Type() != game.EventTypeReaction {
		t.Errorf("expected EventTypeReaction, got %v", e.Type())
	}
}

func TestEventActions_Type(t *testing.T) {
	if (game.EventActions{}).Type() != game.EventTypeActions {
		t.Error("expected EventTypeActions")
	}
}
