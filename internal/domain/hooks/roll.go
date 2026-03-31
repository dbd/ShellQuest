package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
)

type RollCtx struct {
	RollCtx      *roll.Context
	ShouldReroll func(string) bool
}

type BeforeRoll interface{ BeforeRoll(ctx *RollCtx) }
type ModifyRoll interface{ ModifyRoll(ctx *RollCtx) }
type AfterRoll interface{ AfterRoll(result *RollCtx) }
