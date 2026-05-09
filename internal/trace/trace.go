package trace

import (
	"fmt"
	"math/rand/v2"
	"time"
)

var NewSpanId = rand.Uint64

// Level represents the severity/importance of a trace event
type Level uint8

const (
	Debug Level = iota
	Info
	Warn
	Error
)

// Level represents the severity/importance of a trace event
type EventType int

const (
	EventInstant EventType = iota
	EventSpanStart
	EventSpanEnd
)

// String returns the string representation of a Level
func (l Level) String() string {
	switch l {
	case Debug:
		return "Debug"
	case Info:
		return "Info"
	case Warn:
		return "Warn"
	case Error:
		return "Error"
	default:
		return "Unknown"
	}
}

// Event is the interface that all events (EventRaw and typed events) must implement
type Event interface {
	Scope() string
	Level() Level
	Kind() string
	String() string

	SpanID() uint64
	ParentSpanID() uint64
	Type() EventType

	SetSpanID(uint64)
	SetParentSpanID(uint64)
	SetType(EventType)

	// SendToBridge indicates if this event should be sent to UI
	// Returns false for debug/internal events, true for UI-relevant events
	SendToBridge() bool
}

// EventRaw represents a generic structured trace event
// Use this for ad-hoc logging or where typed events don't exist yet
type EventRaw struct {
	SpanId       uint64
	ParentSpanId uint64
	EventType    EventType

	Lvl       Level  // Use Level() method to access
	Scp       string // Use Scope() method to access
	Name      string // Use Kind() method to access
	Fields    map[string]any
	Timestamp time.Time // Auto-populated by Emit if zero
}

// Implement Event interface for EventRaw
func (e *EventRaw) Scope() string { return e.Scp }
func (e *EventRaw) Level() Level  { return e.Lvl }
func (e *EventRaw) Kind() string  { return e.Name }
func (e *EventRaw) String() string {
	if len(e.Fields) == 0 {
		return e.Name
	}
	// Simple format for fallback
	return e.Name + " (fields omitted)"
}
func (e *EventRaw) SpanID() uint64            { return e.SpanId }
func (e *EventRaw) ParentSpanID() uint64      { return e.ParentSpanId }
func (e *EventRaw) Type() EventType           { return e.EventType }
func (e *EventRaw) SetSpanID(id uint64)       { e.SpanId = id }
func (e *EventRaw) SetParentSpanID(id uint64) { e.ParentSpanId = id }
func (e *EventRaw) SetType(et EventType)      { e.EventType = et }
func (e *EventRaw) SendToBridge() bool        { return false } // Debug events stay server-side

// Sink is the interface for trace event consumers
// Accepts both EventRaw and typed events via the Event interface
type Sink interface {
	Emit(Event)
	BeginSpan(e Event) (span Sink, end func(fields map[string]any))
	Close() error
}

// Scope constants for consistent naming
const (
	ScopeAction   = "action"
	ScopeCombat   = "combat"
	ScopeSpell    = "spell"
	ScopeMovement = "movement"
	ScopeAI       = "ai"
	ScopeHook     = "hook"
	ScopeGame     = "game"
)

// Common event names for consistency
const (
	// Action events
	EventActionStart     = "ActionStart"
	EventActionEnd       = "ActionEnd"
	EventActionCancelled = "ActionCancelled"
	EventActionFailed    = "ActionFailed"
	EventBudgetSpent     = "BudgetSpent"
	EventTurnStart       = "TurnStart"
	EventTurnEnd         = "TurnEnd"
	EventTurnFailed      = "TurnFailed"

	// Combat events
	EventAttackRollStart  = "AttackRollStart"
	EventAttackRollResult = "AttackRollResult"
	EventAttackHit        = "AttackHit"
	EventAttackMiss       = "AttackMiss"
	EventDamageRollStart  = "DamageRollStart"
	EventDamageApplied    = "DamageApplied"
	EventActorDied        = "ActorDied"
	EventHookPhase        = "HookPhase"

	// Spell events
	EventCastStart        = "CastStart"
	EventCastResolved     = "CastResolved"
	EventCastExecuted     = "CastExecuted"
	EventCastFailed       = "CastFailed"
	EventTargetValidation = "TargetValidation"
	EventResourcePaid     = "ResourcePaid"

	// Movement events
	EventMoveStart            = "MoveStart"
	EventMoveComplete         = "MoveComplete"
	EventOpportunityTriggered = "OpportunityTriggered"

	// Hook events
	EventHookExecuted  = "HookExecuted"
	EventHookError     = "HookError"
	EventHookCancelled = "HookCancelled"

	// AI events
	EventDecisionStart  = "DecisionStart"
	EventTargetSelected = "TargetSelected"
	EventActionChosen   = "ActionChosen"

	// Misc
	EventRebuiltCapCache = "RebuiltCapCache"
)

func ErrorEvent(name string, err error) *EventRaw {
	if err == nil {
		err = fmt.Errorf("nil")
	}
	return &EventRaw{
		Name: name,
		Lvl:  Error,
		Fields: map[string]any{
			"err": err.Error(),
		},
	}
}

func DebugEvent(name string, fields map[string]any) *EventRaw {
	return &EventRaw{
		Name:   name,
		Lvl:    Debug,
		Fields: fields,
	}
}
