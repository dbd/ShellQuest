package roll

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Roller represents an actor for d20 roll resolution with feature hooks.
// Used by: ExecuteD20 for executing roll hooks (BeforeRoll, ModifyRoll, AfterRoll).
//
// Methods:
// - ID() - Event correlation, logging
// - AllFeatures() - Execute feature hooks
type Roller interface {
	types.ActorIdentity // Composes base ID() method
}

type Rng interface {
	Roll(sides int) int
}

// Type categorizes the type of roll being made
type Type int

const (
	TypeAbilityCheck Type = iota
	TypeAttack
	TypeSavingThrow
	TypeSkillCheck
)

func (t Type) String() string {
	switch t {
	case TypeAbilityCheck:
		return "Ability Check"
	case TypeAttack:
		return "Attack"
	case TypeSavingThrow:
		return "Saving Throw"
	case TypeSkillCheck:
		return "Skill Check"
	default:
		return "Unknown"
	}
}

// Result holds the outcome of a d20 roll
type Result struct {
	Actor Roller
	Type  Type
	Tags  types.Tags

	// Roll details
	RawRoll   int  // The unmodified d20 result
	Rerolled  bool // Was the die rerolled (e.g., Luck)
	Natural1  bool // Rolled a natural 1
	Natural20 bool // Rolled a natural 20

	// Modifiers
	StatModifier int // Ability score modifier
	BonusDice    int // Additional dice rolls (e.g., Bless 1d4)
	FlatBonus    int // Flat bonuses
	Advantage    bool
	Disadvantage bool

	// Final result
	Total int // Final total after all modifiers

	// Target
	DC      int  // Difficulty class (if applicable)
	Success bool // Did the roll meet/exceed DC?
}

// Decider makes choices during roll execution (e.g., whether to use optional rerolls)
// Implementation lives in game layer to handle AI vs player differently
type Decider interface {
	ShouldReroll(reason string) bool
}

// AutoDecider always accepts beneficial rerolls (for AI/NPCs)
type AutoDecider struct{}

func (AutoDecider) ShouldReroll(reason string) bool {
	return true // AI always uses beneficial abilities
}

// Context holds state during roll execution
type Context struct {
	Actor Roller
	Type  Type
	Tags  types.Tags
	Rng   Rng

	// Decision maker (optional, defaults to auto-accept)
	Decider Decider

	// Target
	DC int

	// Modifiers (can be modified by hooks)
	StatModifier int
	FlatBonus    int
	Advantage    bool
	Disadvantage bool

	// Roll state (modified during execution)
	RawRoll   int
	Rerolled  bool
	BonusDice []int // Results of bonus dice (e.g., Bless)

	// Control
	ForceReroll  bool // Set by hooks to request a reroll
	Cancel       bool // Cancel the roll entirely
	CancelReason string
}

// NewContext creates a new roll context with AutoDecider (always accepts rerolls)
func NewContext(a Roller, rollType Type, rng Rng) *Context {
	return &Context{
		Actor:     a,
		Type:      rollType,
		Tags:      make(types.Tags),
		Rng:       rng,
		Decider:   AutoDecider{}, // Default to auto-accept for NPCs
		BonusDice: make([]int, 0),
	}
}

// NewContextWithDecider creates a new roll context with a custom decider
func NewContextWithDecider(a Roller, rollType Type, rng Rng, decider Decider) *Context {
	ctx := NewContext(a, rollType, rng)
	ctx.Decider = decider
	return ctx
}

// ExecuteD20 performs a complete d20 roll with hooks
func ExecuteD20(ctx *Context) *Result {
	// Phase 1: BeforeRoll hooks (setup phase, before any dice)
	executeBeforeRollSetup(ctx)

	if ctx.Cancel {
		return &Result{
			Actor:   ctx.Actor,
			Type:    ctx.Type,
			Tags:    ctx.Tags,
			DC:      ctx.DC,
			Success: false,
		}
	}

	// Phase 2: Roll the d20
	roll := ctx.Rng.Roll(20)
	ctx.RawRoll = roll

	// Phase 2b: BeforeRoll hooks check the raw roll (e.g., Luck checks for 1)
	executeBeforeRoll(ctx)

	// Check for forced reroll (e.g., Luck on 1)
	if ctx.ForceReroll {
		roll = ctx.Rng.Roll(20)
		ctx.RawRoll = roll
		ctx.Rerolled = true
		ctx.ForceReroll = false // Reset flag
	}

	// Handle advantage/disadvantage
	if ctx.Advantage && !ctx.Disadvantage {
		roll2 := ctx.Rng.Roll(20)
		if roll2 > roll {
			ctx.RawRoll = roll2
		}
	} else if ctx.Disadvantage && !ctx.Advantage {
		roll2 := ctx.Rng.Roll(20)
		if roll2 < roll {
			ctx.RawRoll = roll2
		}
	}

	// Phase 3: ModifyRoll hooks (add bonuses, roll bonus dice)
	executeModifyRoll(ctx)

	// Calculate total
	total := ctx.RawRoll + ctx.StatModifier + ctx.FlatBonus
	for _, bonusDie := range ctx.BonusDice {
		total += bonusDie
	}

	// Build result
	result := &Result{
		Actor:        ctx.Actor,
		Type:         ctx.Type,
		Tags:         ctx.Tags,
		RawRoll:      ctx.RawRoll,
		Rerolled:     ctx.Rerolled,
		Natural1:     ctx.RawRoll == 1,
		Natural20:    ctx.RawRoll == 20,
		StatModifier: ctx.StatModifier,
		BonusDice:    sumSlice(ctx.BonusDice),
		FlatBonus:    ctx.FlatBonus,
		Advantage:    ctx.Advantage,
		Disadvantage: ctx.Disadvantage,
		Total:        total,
		DC:           ctx.DC,
		Success:      total >= ctx.DC,
	}

	// Phase 4: AfterRoll hooks
	executeAfterRoll(ctx, result)

	return result
}

// Hook execution helpers

func executeBeforeRollSetup(ctx *Context) {
	// Phase for setting up advantage, etc. (before the roll)
	for _, f := range ctx.Actor.AllFeatures() {
		if hook, ok := f.(BeforeRoll); ok {
			// Only call if RawRoll is 0 (hasn't rolled yet)
			if ctx.RawRoll == 0 {
				hook.BeforeRoll(ctx)
			}
			if ctx.Cancel {
				break
			}
		}
	}
}

func executeBeforeRoll(ctx *Context) {
	// Phase for checking the raw roll result (after d20 rolled)
	for _, f := range ctx.Actor.AllFeatures() {
		if hook, ok := f.(BeforeRoll); ok {
			hook.BeforeRoll(ctx)
			if ctx.ForceReroll {
				break // Stop after first reroll request
			}
		}
	}
}

func executeModifyRoll(ctx *Context) {
	for _, f := range ctx.Actor.AllFeatures() {
		if hook, ok := f.(ModifyRoll); ok {
			hook.ModifyRoll(ctx)
		}
	}
}

func executeAfterRoll(ctx *Context, result *Result) {
	for _, f := range ctx.Actor.AllFeatures() {
		if hook, ok := f.(AfterRoll); ok {
			hook.AfterRoll(result)
		}
	}
}

func sumSlice(slice []int) int {
	sum := 0
	for _, v := range slice {
		sum += v
	}
	return sum
}
