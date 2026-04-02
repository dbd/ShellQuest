package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func TestTurnStartedEvent_Interface(t *testing.T) {
	actorID := types.ActorID(7)
	e := NewTurnStartedEvent(actorID)

	if e.Kind() != "Turn Started Event" {
		t.Errorf("Kind: expected 'Turn Started Event', got %q", e.Kind())
	}
	if e.Level() != trace.Info {
		t.Errorf("Level: expected Info, got %v", e.Level())
	}
	if e.Scope() != "" {
		t.Errorf("Scope: expected empty, got %q", e.Scope())
	}
	if !e.SendToBridge() {
		t.Error("SendToBridge: expected true")
	}
	if e.Actor != actorID {
		t.Errorf("Actor: expected %d, got %d", actorID, e.Actor)
	}
}

func TestTurnStartedEvent_String(t *testing.T) {
	e := NewTurnStartedEvent(types.ActorID(3))
	s := e.String()
	if s == "" {
		t.Error("String: expected non-empty")
	}
}

func TestTurnStartedEvent_SpanFields(t *testing.T) {
	e := NewTurnStartedEvent(types.ActorID(1))
	e.SetSpanID(10)
	e.SetParentSpanID(20)
	e.SetType(trace.EventInstant)

	if e.SpanID() != 10 {
		t.Errorf("SpanID: expected 10, got %d", e.SpanID())
	}
	if e.ParentSpanID() != 20 {
		t.Errorf("ParentSpanID: expected 20, got %d", e.ParentSpanID())
	}
	if e.Type() != trace.EventInstant {
		t.Errorf("Type: expected EventInstant, got %v", e.Type())
	}
}
