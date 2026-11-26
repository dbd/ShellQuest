package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type PlayerController struct {
	actorID    types.ActorID
	PromptFunc func(*types.PromptCtx)
}

func NewPlayer(id types.ActorID, fn func(*types.PromptCtx)) *PlayerController {
	return &PlayerController{actorID: id, PromptFunc: fn}
}

func (c PlayerController) ID() types.ActorID { return c.actorID }
func (c PlayerController) Prompt(prompt *types.PromptCtx) {
	if c.PromptFunc != nil {
		c.PromptFunc(prompt)
	} else {
		prompt.Yes = false
		prompt.Choice = 0
	}
}
func (c PlayerController) IsPlayer() bool { return true }

func (c PlayerController) Act(ctx ControllerCtx, turn TurnCtx) error {
	i := ctx.NextIntent()
	ctx.Emit(i)
	ctx.Done()
	return nil
}

func (c PlayerController) React(ctx ControllerCtx, turn TurnCtx, rctx hooks.ReactionCtx, options []types.FeatureInstanceID) error {
	i := ctx.NextIntent()
	ctx.Emit(i)
	ctx.Done()
	return nil
}
