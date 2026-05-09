package roll

import (
	"sort"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

type InitiativeRoller interface {
	types.ActorIdentity // Composes base ID() method
	Stats() types.Stats
}

type Rng interface {
	Roll(sides int) int
}

type BeforeRoll func(ctx *Context)
type ModifyRoll func(ctx *Context)
type AfterRoll func(ctx *Context)

// Context holds state during roll execution
type Context struct {
	// Used by hooks to determine if they should fire
	RollerID types.ActorID

	Type types.RollType
	Tags types.Tags
	Rng  Rng

	// Target
	DC int

	// Modifiers (can be modified by hooks)
	StatModifier int
	FlatBonus    int
	Advantage    bool
	Disadvantage bool

	// Roll state (modified during execution)
	RawRoll         int
	Rerolled        bool
	RerolledTrigger string
	BonusDice       []int // Results of bonus dice (e.g., Bless)
	BonusRolled     int
	Total           int
	Rolled          int

	// Results
	Natural1  bool
	Natural20 bool
	Success   bool

	// Control
	Cancel       bool // Cancel the roll entirely
	CancelReason string

	// Hooks
	BeforeHooks []BeforeRoll
	ModifyHooks []ModifyRoll
	AfterHooks  []AfterRoll
}

func (c *Context) SetAdvantage()            { c.Advantage = true }
func (c *Context) SetDisadvantage()         { c.Disadvantage = true }
func (c *Context) AddFlatBonus(bonus int)   { c.FlatBonus += bonus }
func (c *Context) GetRawRoll() int          { return c.RawRoll }
func (c *Context) IsCancelled()             { c.Cancel = true }
func (c *Context) RollType() types.RollType { return c.Type }
func (c *Context) Reroll() {
	c.Rerolled = true
	c.RollD20()
}

// NewContext creates a new roll context with AutoDecider (always accepts rerolls)
func NewContext(rollType types.RollType, rng Rng) *Context {
	return &Context{
		Type:      rollType,
		Tags:      make(types.Tags),
		Rng:       rng,
		BonusDice: make([]int, 0),
	}
}

// ExecuteD20 performs a complete d20 roll with hooks
// It is up to the caller to resolve the roll hooks
func (ctx *Context) RollD20() {
	if ctx.Cancel {
		ctx.Success = false
		return
	}

	for _, hook := range ctx.BeforeHooks {
		hook(ctx)
	}

	// Roll the d20
	roll := ctx.Rng.Roll(20)
	ctx.RawRoll = roll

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

	for _, hook := range ctx.ModifyHooks {
		hook(ctx)
	}

	// Calculate total
	total := ctx.RawRoll + ctx.StatModifier + ctx.FlatBonus
	for _, bonusDie := range ctx.BonusDice {
		total += bonusDie
	}

	ctx.Natural1 = ctx.RawRoll == 1
	ctx.Natural20 = ctx.RawRoll == 20
	ctx.BonusRolled = sumSlice(ctx.BonusDice)
	ctx.Total = total

	ctx.Success = ctx.Total >= ctx.DC

	for _, hook := range ctx.AfterHooks {
		hook(ctx)
	}

	ctx.Success = ctx.Total >= ctx.DC
}

func Initiative(a InitiativeRoller, rng Rng) int {
	ctx := NewContext(types.RollTypeInitiative, rng)
	roll := ctx.Rng.Roll(20)
	roll += a.Stats().Modifier(types.Dexterity)
	return roll
}

func SortedInititiave(as []InitiativeRoller, rng Rng) []types.ActorID {
	var ss []types.ActorIDValue
	var order []types.ActorID
	initiative := make(map[types.ActorID]int)
	for _, a := range as {
		initiative[a.ID()] = Initiative(a, rng)
	}
	for k, v := range initiative {
		ss = append(ss, types.ActorIDValue{Key: k, Value: v})
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})
	for _, k := range ss {
		order = append(order, k.Key)
	}
	return order
}

func sumSlice(slice []int) int {
	sum := 0
	for _, v := range slice {
		sum += v
	}
	return sum
}
