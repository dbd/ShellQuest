package effects

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// RecklessAttacking implements the effect-spawned feature that modifies combat behavior while a barbarian is raging.
type RecklessAttacking struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
	actorID  types.ActorID
}

// NewRecklessAttacking creates a new RecklessAttacking feature instance
func NewRecklessAttacking(ctx feature.Ctx) feature.SaveableFeature {
	return &RecklessAttacking{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
		actorID:  ctx.OwnerID,
	}
}

// Type returns the feature type
func (f *RecklessAttacking) Type() types.FeatureKey {
	return types.FeatureRecklessAttacking
}

// ID returns the instance ID
func (f *RecklessAttacking) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *RecklessAttacking) Name() string {
	return "RecklessAttacking"
}

// Priority returns execution priority (default)
func (f *RecklessAttacking) Priority() int {
	return 0
}

// ClassKey returns the class key
func (f *RecklessAttacking) ClassKey() types.ClassKey {
	return f.classKey
}

// BeforeRoll set advantage on attack rolls
func (f *RecklessAttacking) BeforeRoll(ctx *hooks.RollContext) roll.BeforeRoll {
	return func(rctx *roll.Context) {
		if rctx.RollType() == types.RollTypeAttack && ctx.Actor.ID() == f.actorID {
			rctx.Advantage = true
		}
	}

}

func (f *RecklessAttacking) ToParams() types.Params {
	idSet := func(v any) {
		id := types.FeatureInstanceID(v.(uint64))
		if id == types.InvalidFeatureInstanceID || v == 0 {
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
