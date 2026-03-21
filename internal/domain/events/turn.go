package events

import "github.com/dbd/ShellQuest/internal/domain/types"

// TurnStarted signals the beginning of an actor's turn. The reducer resets
// per-turn state (reactions, used features, movement budget).
type TurnStarted struct {
	ActorID    types.ActorID
	TurnNumber int
}

func (TurnStarted) EventKind() string {
	return "Turn Started"
}

// TurnEnded signals that an actor's turn is over and control returns to the
// initiative order.
type TurnEnded struct {
	ActorID    types.ActorID
	TurnNumber int
}

func (TurnEnded) EventKind() string {
	return "Turn Ended"
}

// TurnBudgetSpent records action economy and movement consumed by an intent.
// The reducer decrements the actor's remaining action cost and movement for
// the turn.
type TurnBudgetSpent struct {
	ActorID  types.ActorID
	Cost     types.ActionCost
	Distance types.DistanceTiles
}

func (TurnBudgetSpent) EventKind() string {
	return "Turn Budget Spent"
}

// Negate signals that an actor's intent has been cancelled
// all following events in the stack will be skipped.
type Negate struct {
	SourceActorID types.ActorID
	Reason        string
}

func (Negate) EventKind() string {
	return "Negated"
}
