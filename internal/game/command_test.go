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

func TestEventReroll_Type(t *testing.T) {
	e := game.EventReroll{}
	if e.Type() != game.EventTypeReroll {
		t.Errorf("expected EventTypeReroll, got %v", e.Type())
	}
}

func TestEventModifyRoll_Type(t *testing.T) {
	e := game.EventModifyRoll{}
	if e.Type() != game.EventTypeModifyRoll {
		t.Errorf("expected EventTypeModifyRoll, got %v", e.Type())
	}
}

func TestReactionOption_Accessors(t *testing.T) {
	opt := game.ReactionOption{Name: "Opportunity Attack", Desc: "Attack on leave"}
	if opt.Title() != "Opportunity Attack" {
		t.Errorf("Title: expected 'Opportunity Attack', got %q", opt.Title())
	}
	if opt.Description() != "Attack on leave" {
		t.Errorf("Description: expected 'Attack on leave', got %q", opt.Description())
	}
	if opt.FilterValue() != "Opportunity Attack" {
		t.Errorf("FilterValue: expected 'Opportunity Attack', got %q", opt.FilterValue())
	}
}
