package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// PlayerController reads its actor's choices from the client. The server
// wires the callbacks that reach the client: PromptFunc for prompts,
// ActionsFunc for the activation options sent before each action, and
// ReactionFunc for the reaction options sent when a window opens with at
// least one available.
type PlayerController struct {
	actorID      types.ActorID
	PromptFunc   func(*types.PromptCtx)
	ActionsFunc  func([]types.FeatureOption)
	ReactionFunc func([]types.FeatureOption)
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

// Act sends the actor's activation options, then reads the next intent.
func (c PlayerController) Act(ctx ControllerCtx, turn TurnCtx) error {
	if c.ActionsFunc != nil {
		c.ActionsFunc(ActivationOptions(turn))
	}
	i := ctx.NextIntent()
	ctx.Emit(i)
	ctx.Done()
	return nil
}

// React asks the player only when a reaction to ev is available. The list
// sent includes the unavailable reactions, with their reasons.
func (c PlayerController) React(ctx ControllerCtx, turn TurnCtx, ev events.Event) error {
	defer ctx.Done()
	opts := ReactionOptions(turn, ev)
	if _, ok := FirstAvailable(opts); !ok {
		return nil
	}
	if c.ReactionFunc != nil {
		c.ReactionFunc(opts)
	}
	ctx.Emit(ctx.NextIntent())
	return nil
}
