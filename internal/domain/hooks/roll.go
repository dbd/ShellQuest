package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type RollActor interface {
	types.Classer
	GetResource(types.ResourceKey) *types.Resource
}

type RollContext struct {
	RollCtx  *roll.Context
	Prompter types.Prompter
	Actor    RollActor
	Against  types.EffectType // Condition being saved against; zero for non-condition saves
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
