package species

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Lucky struct {
	id types.FeatureInstanceID

	actorID types.ActorID
}

// NewRage creates a new Rage feature instance
func NewLucky() *feature.Feature {
	var f feature.Feature = &Lucky{id: types.NewFeatureInstanceID()}
	return &f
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

func (f *Lucky) AfterRoll(ctx *roll.Context) {
	if ctx.RollerID != f.actorID {
		return
	}
	if ctx.RawRoll == 1 && ctx.ShouldReroll("Lucky") {
		ctx.Rerolled = true
		ctx.RerolledTrigger = "Lucky"
		ctx.Reroll()
	}
}

func (f *Lucky) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(0),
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
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.actorID) },
			Set: func(v any) {
				f.actorID = types.ActorID(v.(uint64))
			},
		},
	}
}
