package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// PlayerController reads its actor's choices from the client, through the
// callbacks that reach it.
type PlayerController struct {
	actorID  types.ActorID
	prompt   func(*types.PromptCtx)
	actions  func([]types.FeatureOption)
	reaction func([]types.FeatureOption)
}

// NewPlayer creates the controller for player actor id. prompt asks the
// player and fills in the answer; actions sends the activation options before
// each action; reaction sends the reaction options when a window opens with at
// least one available. None may be nil.
func NewPlayer(id types.ActorID, prompt func(*types.PromptCtx), actions, reaction func([]types.FeatureOption)) *PlayerController {
	return &PlayerController{actorID: id, prompt: prompt, actions: actions, reaction: reaction}
}

func (c PlayerController) ID() types.ActorID              { return c.actorID }
func (c PlayerController) Prompt(prompt *types.PromptCtx) { c.prompt(prompt) }
func (c PlayerController) IsPlayer() bool                 { return true }

// Act sends the actor's activation options, then reads the next intent.
func (c PlayerController) Act(ctx ControllerCtx, turn TurnCtx) error {
	c.actions(ActivationOptions(turn))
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
	c.reaction(opts)
	ctx.Emit(ctx.NextIntent())
	return nil
}
