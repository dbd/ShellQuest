package class

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// ExtraAttack implements the Extra Attack class feature: each Attack action
// taken on the owner's turn grants one more attack. used counts the extra
// attacks made this turn.
type ExtraAttack struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
	used     int
}

var (
	_ hooks.ModifyActionUsage = (*ExtraAttack)(nil)
	_ hooks.OnEvent           = (*ExtraAttack)(nil)
)

// NewExtraAttack creates a new ExtraAttack feature instance.
func NewExtraAttack(ctx feature.Ctx) feature.Feature {
	return &ExtraAttack{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
	}
}

func (f *ExtraAttack) Type() types.FeatureKey      { return types.FeatureExtraAttack }
func (f *ExtraAttack) ID() types.FeatureInstanceID { return f.id }
func (f *ExtraAttack) Name() string                { return "Extra Attack" }
func (f *ExtraAttack) ClassKey() types.ClassKey    { return f.classKey }

// ModifyActionUsage covers an attack while fewer extra attacks have been made
// than Attack actions taken this turn. A count, not a bool, so a second Attack
// action from Action Surge gets its own extra attack.
func (f *ExtraAttack) ModifyActionUsage(ctx *hooks.TurnCtx, a types.ActionType) bool {
	if a != types.ActionAttack {
		return false
	}
	taken := 0
	for _, used := range ctx.Budget.ActionsUsed {
		if used == types.ActionAttack {
			taken++
		}
	}
	return f.used < taken
}

// Cost is free: the extra attack is part of the Attack action already taken.
func (f *ExtraAttack) Cost() types.ActionCost { return types.CostFree }

// Use records an extra attack made.
func (f *ExtraAttack) Use(*hooks.UseCtx) { f.used++ }

// OnEvent resets the count when the owner's turn starts.
func (f *ExtraAttack) OnEvent(ctx *hooks.EventCtx) []events.Event {
	if ev, ok := ctx.Event.(events.TurnStarted); ok && ev.ActorID == ctx.Owner.ID() {
		f.used = 0
	}
	return nil
}

func (f *ExtraAttack) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(f.id),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set: func(v any) {
				id := types.FeatureInstanceID(v.(uint64))
				if id == types.InvalidFeatureInstanceID {
					id = types.NewFeatureInstanceID()
				}
				f.id = id
			},
		},
		"class": {
			Default: string(f.classKey),
			Hint:    types.HintString,
			Get:     func() any { return f.classKey },
			Set:     func(v any) { f.classKey = types.ClassKeyFromString(v.(string)) },
		},
		"used": {
			Default: f.used,
			Hint:    types.HintInt,
			Get:     func() any { return f.used },
			Set:     func(v any) { f.used = v.(int) },
		},
	}
}
