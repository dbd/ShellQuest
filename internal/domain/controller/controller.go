package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Controller interface {
	ID() types.ActorID
	Act(ctx ControllerCtx, turn TurnCtx) error
	React(ctx ControllerCtx, turn TurnCtx, rctx hooks.ReactionCtx) error
	NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error)
	Reroll(reason string) bool
	IsPlayer() bool
}

type ControllerCtx struct {
	Sink       trace.Sink
	Emit       func(intent.Intent)
	Done       func()
	NextIntent func() intent.Intent
}

type TurnCtx struct {
	ActorID        types.ActorID
	State          *state.State
	Registry       *registry.Registry
	LastTargeterID types.ActorID
}
