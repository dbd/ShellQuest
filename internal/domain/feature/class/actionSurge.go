package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// ActionSurge implements the Fighter's ActionSurge class feature. Uses are
// tracked in the actor's ResourceActionSurge pool.
type ActionSurge struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
}

var (
	_ hooks.Activatable = (*ActionSurge)(nil)
	_ hooks.OnRest      = (*ActionSurge)(nil)
)

// NewActionSurge creates a new ActionSurge feature instance
func NewActionSurge(ctx feature.Ctx) feature.Feature {
	return &ActionSurge{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
	}
}

// Type returns the feature type
func (f *ActionSurge) Type() types.FeatureKey {
	return types.FeatureActionSurge
}

// ID returns the instance ID
func (f *ActionSurge) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *ActionSurge) Name() string {
	return "Action Surge"
}

// ClassKey returns the class key
func (f *ActionSurge) ClassKey() types.ClassKey {
	return f.classKey
}

func (f *ActionSurge) ToParams() types.Params {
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
	}

	return params
}

func (f *ActionSurge) ActivationSpec(a types.ActorIdentity) hooks.ActivationSpec {
	desc := "Push yourself beyond normal limits and gain an additional action"

	return hooks.ActivationSpec{
		Key:  f.id,
		Name: "ActionSurge",
		Cost: types.CostFree,
		Target: targeting.TargetSpec{
			Mode:        targeting.TargetSelf,
			RequiresLOS: false,
			Filter:      targeting.FilterSelf,
		},
		Description: desc,
		Tags:        types.Tags{},
	}
}

// Cost returns the action economy cost of activating ActionSurge.
func (f *ActionSurge) Cost() types.ActionCost {
	// Check uses remaining
	return types.CostFree
}

// CanActivate returns an error if no ActionSurge uses remain.
func (f *ActionSurge) CanActivate(ctx *hooks.ActivationCtx) error {
	r := ctx.Actor.GetResource(types.ResourceActionSurge)
	if r == nil {
		return fmt.Errorf("action surge: resource not found")
	}
	if r.Used >= r.Uses {
		return fmt.Errorf("action surge: no uses remaining")
	}
	return nil
}

// Activate returns an intent to apply EffectActionSurging to the actor.
func (f *ActionSurge) Activate(ctx *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	result := hooks.ActivationResult{
		Cost: f.Cost(),
		ApplyEffects: []intent.IntentEffect{
			{
				TargetActorID: ctx.Actor.ID(),
				EffectType:    types.EffectActionSurging,
				Duration:      types.DurationInstaneous,
				Source:        f.id,
				Params:        nil,
			},
		},
	}

	return result, nil
}

// OnRest refreshes action surge uses after a short or long rest, based on class level.
func (f *ActionSurge) OnRest(ctx *hooks.RestCtx) error {
	r := ctx.Actor.GetResource(types.ResourceActionSurge)
	if r == nil {
		return fmt.Errorf("action surge: resource not found")
	}
	r.Uses = rules.ResourceCapacity(types.ResourceActionSurge, ctx.Actor.ClassLevel(f.classKey))
	r.Used = 0
	return nil
}

// Use spends an action surge use after activation.
func (f *ActionSurge) Use(ctx *hooks.UseCtx) {
	r := ctx.Actor.GetResource(types.ResourceActionSurge)
	if r != nil {
		r.Used++
	}
}
