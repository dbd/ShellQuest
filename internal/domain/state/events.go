package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// EventRaw represents a generic structured trace event
// Use this for ad-hoc logging or where typed events don't exist yet
type TurnStartedEvent struct {
	trace.EventRaw
	Actor types.ActorID
}

// Implement Event interface for EventRaw
func (e *TurnStartedEvent) Scope() string      { return "" }
func (e *TurnStartedEvent) Level() trace.Level { return trace.Info }
func (e *TurnStartedEvent) Kind() string       { return "Turn Started Event" }
func (e *TurnStartedEvent) String() string {
	return fmt.Sprintf("%d's turn started", e.Actor)
}
func (e *TurnStartedEvent) SpanID() uint64             { return e.SpanId }
func (e *TurnStartedEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *TurnStartedEvent) Type() trace.EventType      { return e.EventType }
func (e *TurnStartedEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *TurnStartedEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *TurnStartedEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *TurnStartedEvent) SendToBridge() bool         { return true }

func NewTurnStartedEvent(actor types.ActorID) *TurnStartedEvent {
	return &TurnStartedEvent{
		EventRaw: trace.EventRaw{
			Fields: map[string]any{
				"actor": actor,
			},
		},
		Actor: actor,
	}
}
