package resolve

import (
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func TestNewReactedEvent(t *testing.T) {
	e := NewReactedEvent(1, 2, types.TriggerLeavesReach)
	if e.Initiator != 1 {
		t.Errorf("Initiator: expected 1, got %d", e.Initiator)
	}
	if e.Reactor != 2 {
		t.Errorf("Reactor: expected 2, got %d", e.Reactor)
	}
	if e.Trigger != types.TriggerLeavesReach {
		t.Errorf("Trigger: expected TriggerLeavesReach, got %v", e.Trigger)
	}
	if e.Kind() != "Reacted Event" {
		t.Errorf("Kind: expected 'Reacted Event', got %q", e.Kind())
	}
	if e.Scope() != "" {
		t.Errorf("Scope: expected empty, got %q", e.Scope())
	}
	if e.Level() != trace.Info {
		t.Errorf("Level: expected Info, got %v", e.Level())
	}
	if !strings.Contains(e.String(), "2") {
		t.Errorf("String: expected reactor ID in output, got %q", e.String())
	}
	if !e.SendToBridge() {
		t.Error("SendToBridge: expected true")
	}
	e.SetSpanID(99)
	if e.SpanID() != 99 {
		t.Errorf("SpanID: expected 99, got %d", e.SpanID())
	}
	e.SetParentSpanID(88)
	if e.ParentSpanID() != 88 {
		t.Errorf("ParentSpanID: expected 88, got %d", e.ParentSpanID())
	}
	e.SetType(trace.EventInstant)
	if e.Type() != trace.EventInstant {
		t.Errorf("Type: expected EventInstant, got %v", e.Type())
	}
}

func TestNewAttackEvent(t *testing.T) {
	e := NewAttackEvent(1, 2)
	if e.Attacker != 1 {
		t.Errorf("Attacker: expected 1, got %d", e.Attacker)
	}
	if e.Defender != 2 {
		t.Errorf("Defender: expected 2, got %d", e.Defender)
	}
	if e.Kind() != "Attack Event" {
		t.Errorf("Kind: expected 'Attack Event', got %q", e.Kind())
	}
	if e.Scope() != "" {
		t.Errorf("Scope: expected empty, got %q", e.Scope())
	}
	if e.Level() != trace.Info {
		t.Errorf("Level: expected Info")
	}
	if !e.SendToBridge() {
		t.Error("SendToBridge: expected true")
	}
	s := e.String()
	if !strings.Contains(s, "1") || !strings.Contains(s, "2") {
		t.Errorf("String: expected attacker/defender IDs, got %q", s)
	}
	e.SetSpanID(10)
	if e.SpanID() != 10 {
		t.Errorf("SpanID: expected 10, got %d", e.SpanID())
	}
	e.SetParentSpanID(20)
	if e.ParentSpanID() != 20 {
		t.Errorf("ParentSpanID: expected 20, got %d", e.ParentSpanID())
	}
	e.SetType(trace.EventInstant)
	if e.Type() != trace.EventInstant {
		t.Errorf("Type: expected EventInstant, got %v", e.Type())
	}
}

func TestNewAttackRollEvent(t *testing.T) {
	e := NewAttackRollEvent(1, 2, 15, 3, 12, true, false, "")
	if e.RawRoll != 15 {
		t.Errorf("RawRoll: expected 15, got %d", e.RawRoll)
	}
	if e.Bonus != 3 {
		t.Errorf("Bonus: expected 3, got %d", e.Bonus)
	}
	if !e.Success {
		t.Error("Success: expected true")
	}
	if e.Kind() != "Attack Event" {
		t.Errorf("Kind: expected 'Attack Event', got %q", e.Kind())
	}
	if e.Scope() != "" {
		t.Errorf("Scope: expected empty, got %q", e.Scope())
	}
	if e.Level() != trace.Info {
		t.Errorf("Level: expected Info")
	}
	if !e.SendToBridge() {
		t.Error("SendToBridge: expected true")
	}
	if !strings.Contains(e.String(), "Success") {
		t.Errorf("String: expected 'Success', got %q", e.String())
	}
	e2 := NewAttackRollEvent(1, 2, 5, 0, 12, false, true, "Lucky")
	if !strings.Contains(e2.String(), "Failed") {
		t.Errorf("String: expected 'Failed' on miss, got %q", e2.String())
	}
	e.SetSpanID(7)
	if e.SpanID() != 7 {
		t.Errorf("SpanID: expected 7, got %d", e.SpanID())
	}
	e.SetParentSpanID(5)
	if e.ParentSpanID() != 5 {
		t.Errorf("ParentSpanID: expected 5, got %d", e.ParentSpanID())
	}
	e.SetType(trace.EventInstant)
	if e.Type() != trace.EventInstant {
		t.Errorf("Type: expected EventInstant, got %v", e.Type())
	}
}

func TestNewDamageEvent(t *testing.T) {
	e := NewDamageEvent(3, []int{}, dice.Dice{}, 2, 10, 8)
	if e.Target != 3 {
		t.Errorf("Target: expected 3, got %d", e.Target)
	}
	if e.Damage != 10 {
		t.Errorf("Damage: expected 10, got %d", e.Damage)
	}
	if e.Taken != 8 {
		t.Errorf("Taken: expected 8, got %d", e.Taken)
	}
	if e.Kind() != "Damage Event" {
		t.Errorf("Kind: expected 'Damage Event', got %q", e.Kind())
	}
	if e.Scope() != "" {
		t.Errorf("Scope: expected empty, got %q", e.Scope())
	}
	if e.Level() != trace.Info {
		t.Errorf("Level: expected Info")
	}
	if !e.SendToBridge() {
		t.Error("SendToBridge: expected true")
	}
	if !strings.Contains(e.String(), "3") {
		t.Errorf("String: expected target ID, got %q", e.String())
	}
	e.SetSpanID(42)
	if e.SpanID() != 42 {
		t.Errorf("SpanID: expected 42, got %d", e.SpanID())
	}
	e.SetParentSpanID(41)
	if e.ParentSpanID() != 41 {
		t.Errorf("ParentSpanID: expected 41, got %d", e.ParentSpanID())
	}
	e.SetType(trace.EventInstant)
	if e.Type() != trace.EventInstant {
		t.Errorf("Type: expected EventInstant, got %v", e.Type())
	}
}
