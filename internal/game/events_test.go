package game_test

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
)

func TestRouteError_TraceInterface(t *testing.T) {
	err := errors.New("no route found")
	re := game.NewRouteError(err)

	if re.Kind() != "Failed to route" {
		t.Errorf("Kind: expected 'Failed to route', got %q", re.Kind())
	}
	if re.String() != err.Error() {
		t.Errorf("String: expected %q, got %q", err.Error(), re.String())
	}
	if re.Level() != trace.Info {
		t.Errorf("Level: expected Info, got %v", re.Level())
	}
	if re.Scope() != "" {
		t.Errorf("Scope: expected empty, got %q", re.Scope())
	}
	if !re.SendToBridge() {
		t.Error("SendToBridge: expected true")
	}
}

func TestRouteError_SpanFields(t *testing.T) {
	re := game.NewRouteError(errors.New("err"))
	re.SetSpanID(42)
	re.SetParentSpanID(99)
	re.SetType(trace.EventInstant)

	if re.SpanID() != 42 {
		t.Errorf("SpanID: expected 42, got %d", re.SpanID())
	}
	if re.ParentSpanID() != 99 {
		t.Errorf("ParentSpanID: expected 99, got %d", re.ParentSpanID())
	}
	if re.Type() != trace.EventInstant {
		t.Errorf("Type: expected EventInstant, got %v", re.Type())
	}
}
