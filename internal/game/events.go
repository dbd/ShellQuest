package game

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// routeError represents a generic structured trace event
// Use this for ad-hoc logging or where typed events don't exist yet
type RouteError struct {
	trace.EventRaw
	Err error
}

// Implement Event interface for EventRaw
func (e *RouteError) Scope() string      { return "" }
func (e *RouteError) Level() trace.Level { return trace.Info }
func (e *RouteError) Kind() string       { return "Failed to route" }
func (e *RouteError) String() string {
	return e.Err.Error()
}
func (e *RouteError) SpanID() uint64             { return e.SpanId }
func (e *RouteError) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *RouteError) Type() trace.EventType      { return e.EventType }
func (e *RouteError) SetSpanID(id uint64)        { e.SpanId = id }
func (e *RouteError) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *RouteError) SetType(et trace.EventType) { e.EventType = et }
func (e *RouteError) SendToBridge() bool         { return true }

func NewRouteError(err error) *RouteError {
	return &RouteError{
		EventRaw: trace.EventRaw{
			Lvl: trace.Error,
		},
		Err: err,
	}
}

type ActorDiedEvent struct {
	trace.EventRaw
	ActorID   types.ActorID
	ActorName string
}

func (e *ActorDiedEvent) Scope() string              { return "" }
func (e *ActorDiedEvent) Level() trace.Level         { return trace.Info }
func (e *ActorDiedEvent) Kind() string               { return "Actor Died" }
func (e *ActorDiedEvent) String() string             { return e.ActorName + " has died!" }
func (e *ActorDiedEvent) SpanID() uint64             { return e.SpanId }
func (e *ActorDiedEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *ActorDiedEvent) Type() trace.EventType      { return e.EventType }
func (e *ActorDiedEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *ActorDiedEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *ActorDiedEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *ActorDiedEvent) SendToBridge() bool         { return true }

func NewActorDiedEvent(id types.ActorID, name string) *ActorDiedEvent {
	return &ActorDiedEvent{
		ActorID:   id,
		ActorName: name,
	}
}
