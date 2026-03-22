package events

import "github.com/dbd/ShellQuest/internal/domain/types"

// Move moves the actor to the target position.
const TypeMove = "TypeMove"

type Move struct {
	TargetActorID types.ActorID
	TargetPos     types.Pos
	FromPos       types.Pos
}

func (Move) EventKind() string {
	return TypeMove
}
