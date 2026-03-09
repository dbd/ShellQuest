package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type PlayerController struct {
	actorID types.ActorID
}

func NewPlayer(id types.ActorID) *PlayerController {
	return &PlayerController{actorID: id}
}

func (c PlayerController) ID() types.ActorID { return c.actorID }
func (c PlayerController) NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error) {
	return nil, nil
}
