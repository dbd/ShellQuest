package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type AIController struct {
	actorID types.ActorID
}

func NewAI(id types.ActorID) *AIController {
	return &AIController{actorID: id}
}

func (c AIController) ID() types.ActorID { return c.actorID }
func (c AIController) NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error) {
	var target *state.Actor
	for _, actor := range turn.State.Actors {
		if actor.ID() != c.actorID {
			target = actor
		}
	}
	if target != nil {
		return intent.IntentAttack{
			AttackerID: c.actorID,
			DefenderID: target.ID(),
		}, nil
	}
	return nil, nil
}
