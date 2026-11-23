package species

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type FeyAncestry struct {
	id      types.FeatureInstanceID
	actorID types.ActorID
}

func NewFeyAncestry(ctx feature.Ctx) feature.SaveableFeature {
	return &FeyAncestry{id: ctx.InstanceID(), actorID: ctx.OwnerID}
}

func (f *FeyAncestry) Type() types.FeatureKey      { return types.FeatureFeyAncestry }
func (f *FeyAncestry) ID() types.FeatureInstanceID { return f.id }
func (f *FeyAncestry) Name() string                { return "Fey Ancestry" }
func (f *FeyAncestry) Priority() int               { return 0 }

func (f *FeyAncestry) BeforeRoll(ctx *hooks.RollContext) roll.BeforeRoll {
	return func(rctx *roll.Context) {
		if rctx.RollerID != f.actorID {
			return
		}
		if rctx.Type != types.RollTypeSavingThrow {
			return
		}
		if ctx.Against == types.EffectCharmed {
			rctx.SetAdvantage()
		}
	}
}

func (f *FeyAncestry) ToParams() types.Params {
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
