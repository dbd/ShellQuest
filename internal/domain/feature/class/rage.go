package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Rage implements the Rogue's Rage feature
type Rage struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey

	// State
	used int
	uses int
}

// NewRage creates a new Rage feature instance
func NewRage(id types.FeatureInstanceID, ck types.ClassKey) *Rage {
	return &Rage{
		id:       id,
		classKey: ck,
		used:     0,
	}
}

// Type returns the feature type
func (f *Rage) Type() types.FeatureKey {
	return types.FeatureRage
}

// ID returns the instance ID
func (f *Rage) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *Rage) Name() string {
	return "Rage"
}

// Priority returns execution priority (default)
func (f *Rage) Priority() int {
	return 0
}

// ClassKey returns the class key
func (f *Rage) ClassKey() types.ClassKey {
	return f.classKey
}

func (f *Rage) ActivationSpec(a types.ActorIdentity) hooks.ActivationSpec {
	desc := "Enter a rage to increase damage dealt and decrease damage take"

	return hooks.ActivationSpec{
		Key:  f.id,
		Name: "Rage",
		Cost: types.CostBonusAction,
		Target: targeting.TargetSpec{
			Mode:        targeting.TargetSelf,
			Range:       0, // Self-target only
			RequiresLOS: false,
			Filter:      targeting.FilterSelf,
		},
		Description: desc,
		Tags:        types.Tags{},
	}
}

// CanActivate validates if Cunning Disengage can be used
func (f *Rage) Cost() types.ActionCost {
	// Check uses remaining
	return types.CostBonusAction
}

// CanActivate validates if Cunning Disengage can be used
func (f *Rage) CanActivate(ctx *hooks.ActivationCtx) error {
	// Check uses remaining
	if f.used >= f.uses {
		return fmt.Errorf("rage: no uses remaining")
	}
	return nil
}

// Activate executes Cunning Disengage by returning an intent to apply Disengaged effect
// The engine applies the effect centrally, preserving mutation boundaries
func (f *Rage) Activate(ctx *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	result := hooks.ActivationResult{
		Cost: f.Cost(),
		ApplyEffects: []intent.IntentEffect{
			{
				TargetActorID: ctx.Actor.ID(),
				EffectType:    types.EffectRaging,
				Duration:      1,
				Source:        f.id,
				Params:        nil,
			},
		},
	}

	return result, nil
}

// Activate executes Cunning Disengage by returning an intent to apply Disengaged effect
// The engine applies the effect centrally, preserving mutation boundaries
func (f *Rage) OnRest(ctx *hooks.RestCtx) error {
	cl := ctx.Actor.ClassLevel(f.classKey)
	uses := [20]int{2, 2, 3, 3, 3, 4, 4, 4, 4, 4, 4, 5, 5, 5, 5, 5, 6, 6, 6, 6}
	f.uses = uses[cl]
	return nil
}

// Activate executes Cunning Disengage by returning an intent to apply Disengaged effect
// The engine applies the effect centrally, preserving mutation boundaries
func (f *Rage) Use() {
	f.uses -= 1
}
