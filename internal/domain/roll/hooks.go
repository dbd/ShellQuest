package roll

// BeforeRoll is called before the d20 is rolled
// Can set ForceReroll to reroll (e.g., Luck), or Cancel to prevent the roll
type BeforeRoll interface {
	BeforeRoll(ctx *Context)
}

// ModifyRoll is called after the d20 is rolled but before total is calculated
// Can add FlatBonus, roll BonusDice, grant Advantage, etc.
type ModifyRoll interface {
	ModifyRoll(ctx *Context)
}

// AfterRoll is called after the roll is complete with the final result
// For reactions, triggers, etc.
type AfterRoll interface {
	AfterRoll(result *Result)
}
