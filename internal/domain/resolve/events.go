package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// EventRaw represents a generic structured trace event
// Use this for ad-hoc logging or where typed events don't exist yet
type ReactedEvent struct {
	trace.EventRaw
	Initiator types.ActorID
	Reactor   types.ActorID
	Trigger   types.ReactionTrigger
}

// Implement Event interface for EventRaw
func (e *ReactedEvent) Scope() string      { return "" }
func (e *ReactedEvent) Level() trace.Level { return trace.Info }
func (e *ReactedEvent) Kind() string       { return "Reacted Event" }
func (e *ReactedEvent) String() string {
	return fmt.Sprintf("%d reacted to %d %s", e.Reactor, e.Initiator, e.Trigger)
}
func (e *ReactedEvent) SpanID() uint64             { return e.SpanId }
func (e *ReactedEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *ReactedEvent) Type() trace.EventType      { return e.EventType }
func (e *ReactedEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *ReactedEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *ReactedEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *ReactedEvent) SendToBridge() bool         { return true }

func NewReactedEvent(initiator, reactor types.ActorID, trigger types.ReactionTrigger) *ReactedEvent {
	return &ReactedEvent{
		EventRaw: trace.EventRaw{
			Fields: map[string]any{
				"initiator": initiator,
				"reactor":   reactor,
				"trigger":   trigger,
			},
		},
		Initiator: initiator,
		Reactor:   reactor,
		Trigger:   trigger,
	}
}
