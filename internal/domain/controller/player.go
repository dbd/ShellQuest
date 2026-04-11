package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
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

func (c PlayerController) Act(ctx ControllerCtx, turn TurnCtx) error {
	i := ctx.NextIntent()
	ctx.Emit(i)
	ctx.Done()
	return nil
}

func (c PlayerController) React(ctx ControllerCtx, turn TurnCtx, rctx hooks.ReactionCtx) error {
	i := ctx.NextIntent()
	ctx.Emit(i)
	ctx.Done()
	return nil
}

func (c PlayerController) NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error) {
	return nil, nil
}
