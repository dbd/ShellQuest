package species

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Lucky struct {
	id types.FeatureInstanceID

	actorID types.ActorID
}

// NewLucky creates a new Lucky feature instance
func NewLucky(ctx feature.Ctx) feature.SaveableFeature {
	return &Lucky{id: ctx.InstanceID(), actorID: ctx.OwnerID}
}

// Type returns the feature type
func (f *Lucky) Type() types.FeatureKey {
	return types.FeatureLucky
}

// ID returns the instance ID
func (f *Lucky) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *Lucky) Name() string {
	return "Lucky"
}

// Priority returns execution priority (default)
func (f *Lucky) Priority() int {
	return 0
}

func (f *Lucky) AfterRoll(ctx *hooks.RollContext) roll.AfterRoll {
	return func(rctx *roll.Context) {
		if rctx.RollerID != f.actorID {
			return
		}
		if rctx.RerolledTrigger == string(f.Type()) {
			return
		}
		if rctx.RawRoll == 1 {
			prompt := types.PromptCtx{
				Title:       "Lucky",
				Description: "Rolled a natural 1, reroll using the lucky feat?",
				Boolean:     true,
			}
			ctx.Prompter.Prompt(&prompt)
			if prompt.Yes {
				rctx.Rerolled = true
				rctx.RerolledTrigger = string(f.Type())
				rctx.Reroll()
			}
		}
	}
}

func (f *Lucky) ToParams() types.Params {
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
		"actorID": {
			Default: uint64(f.actorID),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.actorID) },
			Set: func(v any) {
				f.actorID = types.ActorID(v.(uint64))
			},
		},
	}
}
