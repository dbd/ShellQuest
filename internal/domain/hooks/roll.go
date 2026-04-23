package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
)

type BeforeRoll interface{ BeforeRoll(ctx *roll.Context) }
type ModifyRoll interface{ ModifyRoll(ctx *roll.Context) }
type AfterRoll interface{ AfterRoll(result *roll.Context) }
