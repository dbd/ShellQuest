package class

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// TacticalMind implements the Barbarian's TacticalMind class feature
type TacticalMind struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey

	actorID types.ActorID
}

// NewTacticalMind creates a new TacticalMind feature instance
func NewTacticalMind(ctx feature.Ctx) feature.SaveableFeature {
	return &TacticalMind{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
		actorID:  ctx.OwnerID,
	}
}

// Type returns the feature type
func (f *TacticalMind) Type() types.FeatureKey {
	return types.FeatureTacticalMind
}

// ID returns the instance ID
func (f *TacticalMind) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *TacticalMind) Name() string {
	return "Tactical Mind"
}

// Priority returns execution priority (default)
func (f *TacticalMind) Priority() int {
	return 0
}

// ClassKey returns the class key
func (f *TacticalMind) ClassKey() types.ClassKey {
	return f.classKey
}

func (f *TacticalMind) ToParams() types.Params {
	idSet := func(v any) {
		id := types.FeatureInstanceID(v.(uint64))
		if id == types.InvalidFeatureInstanceID {
			id = types.NewFeatureInstanceID()
		}
		f.id = id
	}
	params := types.Params{
		"id": {
			Default: uint64(f.id),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set:     idSet,
		},
		"class": {
			Default: string(f.classKey),
			Hint:    types.HintString,
			Get:     func() any { return f.classKey },
			Set:     func(v any) { f.classKey = types.ClassKeyFromString(v.(string)) },
		},
		"actorID": {
			Default: uint64(f.actorID),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.actorID) },
			Set: func(v any) {
				f.actorID = types.ActorID(v.(uint64))
			},
		},
	}

	return params
}

// Use decrements remaining tactical mind uses after activation.
func (f *TacticalMind) Use(ctx *hooks.UseCtx) {
	r := ctx.Actor.GetResource(types.ResourceSecondWind)
	if r != nil {
		r.Used++
	}
}

func (f *TacticalMind) AfterRoll(ctx *hooks.RollContext) roll.AfterRoll {
	return func(rctx *roll.Context) {
		if rctx.RollerID != f.actorID {
			return
		}
		if rctx.RerolledTrigger == string(types.FeatureTacticalMind) {
			return
		}
		r := ctx.Actor.GetResource(types.ResourceSecondWind)
		if r == nil || r.Uses-r.Used < 1 {
			return
		}
		if !rctx.Success {
			prompt := types.PromptCtx{
				Title:       "Tactical Mind",
				Description: "Expend a Second Wind to add a D10? Only consume if the roll passes",
				Boolean:     true,
			}
			ctx.Prompter.Prompt(&prompt)
			if prompt.Yes {
				rctx.Rerolled = true
				rctx.RerolledTrigger = string(types.FeatureTacticalMind)
				rctx.Reroll()
				if rctx.Success {
					f.Use(&hooks.UseCtx{Actor: ctx.Actor})
				}
			}
		}
	}
}
