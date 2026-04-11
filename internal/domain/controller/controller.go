package controller

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Controller interface {
	ID() types.ActorID
	NextIntent(ctx ControllerCtx, turn TurnCtx) (intent.Intent, error)
	Reroll(reason string) bool
	IsPlayer() bool
}

type ControllerCtx struct {
	Sink trace.Sink
}

type TurnCtx struct {
	ActorID        types.ActorID
	State          *state.State
	Registry       *registry.Registry
	LastTargeterID types.ActorID
}
