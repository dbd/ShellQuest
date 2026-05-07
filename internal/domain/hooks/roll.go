package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type RollActor interface {
	types.ActorIdentity
	GetResource(types.ResourceKey) *types.Resource
}

type RollContext struct {
	RollCtx  *roll.Context
	Prompter types.Prompter
	Actor    RollActor
}

type BeforeRoll interface {
	BeforeRoll(ctx *RollContext) roll.BeforeRoll
}

type ModifyRoll interface {
	ModifyRoll(ctx *RollContext) roll.ModifyRoll
}

type AfterRoll interface {
	AfterRoll(result *RollContext) roll.AfterRoll
}
