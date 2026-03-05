package hooks

type RollCtx interface {
	SetAdvantage()
	SetDisadvantage()
	AddFlatBonus(bonus int)
	SetForceReroll()
	GetRawRoll() int
	IsCancelled()
}

type RollResult interface {
	TotalRoll() int
	IsNatural20() bool
	IsNatural1() bool
}

type BeforeRoll interface{ BeforeRoll(ctx RollCtx) }
type ModifyRoll interface{ ModifyRoll(ctx RollCtx) }
type AfterRoll interface{ AfterRoll(result RollResult) }
