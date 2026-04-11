package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type PlayerController struct {
	actorID    types.ActorID
	RerollFunc func(string) bool
}

func NewPlayer(id types.ActorID, fn func(string) bool) *PlayerController {
	return &PlayerController{actorID: id, RerollFunc: fn}
}

func (c PlayerController) ID() types.ActorID { return c.actorID }
func (c PlayerController) Reroll(reason string) bool {
	if c.RerollFunc == nil {
		return false
	}
	return c.RerollFunc(reason)
}
func (c PlayerController) IsPlayer() bool { return true }
func (c PlayerController) NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error) {
	return nil, nil
}
