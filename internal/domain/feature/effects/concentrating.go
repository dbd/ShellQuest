package effects

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Concentrating implements the effect-spawned feature that modifies combat behavior while a barbarian is concentrating.
type Concentrating struct {
	id             types.FeatureInstanceID
	castInstanceID types.CastInstanceID
}

// NewConcentrating creates a new Concentrating feature instance
func NewConcentrating(ctx feature.Ctx) feature.SaveableFeature {
	return &Concentrating{id: ctx.InstanceID()}
}

// Type returns the feature type
func (f *Concentrating) Type() types.FeatureKey {
	return types.FeatureConcentrating
}

// ID returns the instance ID
func (f *Concentrating) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *Concentrating) Name() string {
	return "Concentrating"
}

// Priority returns execution priority (default)
func (f *Concentrating) Priority() int {
	return 0
}

func (f *Concentrating) ConcentrationCheck(ctx *hooks.ConcentrationCheckCtx) {
	ctx.Roll.StatModifier = rules.SavingThrowBonus(ctx.Actor, types.Constitution)
	ctx.Roll.DC = min(max(ctx.ActualDamage/2, 10), 30)
	ctx.Roll.RollD20()
	ctx.Failed = !ctx.Roll.Success
	ctx.CastInstanceID = f.castInstanceID
}

func (f *Concentrating) ToParams() types.Params {
	params := types.Params{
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
		"castInstanceID": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.castInstanceID) },
			Set: func(v any) {
				f.castInstanceID = types.CastInstanceID(v.(uint64))
			},
		},
	}
	return params
}
