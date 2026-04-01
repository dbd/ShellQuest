package species

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Lucky struct {
	id types.FeatureInstanceID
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

func (f *Lucky) AfterRoll(ctx *hooks.RollCtx) {
	if ctx.RollCtx.RawRoll == 1 && ctx.ShouldReroll("Lucky") {
		ctx.RollCtx.Rerolled = true
		ctx.RollCtx.RerolledTrigger = "Lucky"
		ctx.RollCtx.Reroll()
	}
}
