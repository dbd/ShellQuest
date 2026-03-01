package hooks

import "github.com/dbd/ShellQuest/internal/domain/types"

type TurnActor interface {
	ID() types.ActorID
	BaseMove() types.DistanceFeet
}
