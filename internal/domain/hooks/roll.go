package hooks

import "github.com/dbd/ShellQuest/internal/domain/types"

type RollCtx interface {
	SetAdvantage()
	SetDisadvantage()
	AddFlatBonus(bonus int)
	GetRawRoll() int
	IsCancelled()
	RollType() types.RollType
	Reroll(reason string) bool
}

type RollResult interface {
	TotalRoll() int
	IsNatural20() bool
	IsNatural1() bool
}

type BeforeRoll interface{ BeforeRoll(ctx RollCtx) }
type ModifyRoll interface{ ModifyRoll(ctx RollCtx) }
type AfterRoll interface{ AfterRoll(result RollResult) }
