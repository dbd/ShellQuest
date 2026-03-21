package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// EventRaw represents a generic structured trace event
// Use this for ad-hoc logging or where typed events don't exist yet
type reactedEvent struct {
	trace.EventRaw
	Initiator types.ActorID
	Reactor   types.ActorID
	Trigger   types.ReactionTrigger
}

// Implement Event interface for EventRaw
func (e *reactedEvent) Scope() string      { return "" }
func (e *reactedEvent) Level() trace.Level { return trace.Info }
func (e *reactedEvent) Kind() string       { return "Reacted Event" }
func (e *reactedEvent) String() string {
	return fmt.Sprintf("%d reacted to %d %s", e.Reactor, e.Initiator, e.Trigger)
}
func (e *reactedEvent) SpanID() uint64             { return e.SpanId }
func (e *reactedEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *reactedEvent) Type() trace.EventType      { return e.EventType }
func (e *reactedEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *reactedEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *reactedEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *reactedEvent) SendToBridge() bool         { return true }

func ReactedEvent(initiator, reactor types.ActorID, trigger types.ReactionTrigger) *reactedEvent {
	return &reactedEvent{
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
