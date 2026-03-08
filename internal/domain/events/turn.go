package events

import "github.com/dbd/ShellQuest/internal/domain/types"

type TurnStarted struct {
	ActorID    types.ActorID
	TurnNumber int
}

func (TurnStarted) EventKind() string {
	return "Turn Started"
}

type TurnEnded struct {
	ActorID    types.ActorID
	TurnNumber int
}

func (TurnEnded) EventKind() string {
	return "Turn Ended"
}

type TurnBudgetSpent struct {
	ActorID  types.ActorID
	Cost     types.ActionCost
	Distance types.DistanceTiles
}

func (TurnBudgetSpent) EventKind() string {
	return "Turn Budget spent"
}
