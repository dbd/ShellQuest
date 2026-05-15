package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// SecondWind implements the Barbarian's SecondWind class feature
type SecondWind struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
}

// NewSecondWind creates a new SecondWind feature instance
func NewSecondWind(ck types.ClassKey) *feature.Feature {
	var f feature.Feature = &SecondWind{
		id:       types.NewFeatureInstanceID(),
		classKey: ck,
	}
	return &f
}

// Type returns the feature type
func (f *SecondWind) Type() types.FeatureKey {
	return types.FeatureSecondWind
}

// ID returns the instance ID
func (f *SecondWind) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *SecondWind) Name() string {
	return "Second Wind"
}

// Priority returns execution priority (default)
func (f *SecondWind) Priority() int {
	return 0
}

// ClassKey returns the class key
func (f *SecondWind) ClassKey() types.ClassKey {
	return f.classKey
}

func (f *SecondWind) ToParams() types.Params {
	idSet := func(v any) {
		id := types.FeatureInstanceID(v.(uint64))
		if id == types.InvalidFeatureInstanceID {
			id = types.NewFeatureInstanceID()
		}
		f.id = id
	}
	params := types.Params{
		"id": {
			Default: uint64(0),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set:     idSet,
		},
		"class": {
			Default: "class.SecondWind",
			Hint:    types.HintString,
			Get:     func() any { return f.classKey },
			Set:     func(v any) { f.classKey = types.ClassKeyFromString(v.(string)) },
		},
	}

	return params
}

func (f *SecondWind) ActivationSpec(a types.ActorIdentity) hooks.ActivationSpec {
	desc := "Draw from stamina to heal 1d10."

	return hooks.ActivationSpec{
		Key:  f.id,
		Name: "SecondWind",
		Cost: types.CostBonusAction,
		Target: targeting.TargetSpec{
			Mode:        targeting.TargetSelf,
			RequiresLOS: false,
			Filter:      targeting.FilterSelf,
		},
		Description: desc,
		Tags:        types.Tags{},
	}
}

// Cost returns the action economy cost of activating SecondWind.
func (f *SecondWind) Cost() types.ActionCost {
	// Check uses remaining
	return types.CostBonusAction
}

// CanActivate returns an error if no SecondWind uses remain.
func (f *SecondWind) CanActivate(ctx *hooks.ActivationCtx) error {
	// Check uses remaining
	r := ctx.Actor.GetResource(types.ResourceSecondWind)
	if r == nil {
		return fmt.Errorf("second wind: resource not found")
	}
	if r.Used >= r.Uses {
		return fmt.Errorf("second wind: no uses remaining")
	}
	return nil
}

// Activate returns an intent to apply EffectRaging to the actor.
func (f *SecondWind) Activate(ctx *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	cl := ctx.Actor.ClassLevel(f.classKey)
	result := hooks.ActivationResult{
		Cost: f.Cost(),
		HealIntent: []intent.IntentHeal{
			{
				TargetID: ctx.Actor.ID(),
				Dice:     dice.Dice{dice.D10},
				Base:     cl,
			},
		},
	}

	return result, nil
}

// OnRest refreshes second wind uses after a rest, based on barbarian class level.
func (f *SecondWind) OnRest(ctx *hooks.RestCtx) error {
	if !ctx.LongRest {
		r := ctx.Actor.GetResource(types.ResourceSecondWind)
		if r == nil {
			return fmt.Errorf("second wind: resource not found")
		}
		if r.Used > 0 {
			r.Used--
		}
	} else {
		r := ctx.Actor.GetResource(types.ResourceSecondWind)
		if r == nil {
			return fmt.Errorf("second wind: resource not found")
		}
		cl := ctx.Actor.ClassLevel(f.classKey)
		r.Uses = [21]int{0, 2, 2, 3, 3, 3, 3, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4}[cl]
		r.Used = 0
	}
	return nil
}

// Use decrements remaining second wind uses after activation.
func (f *SecondWind) Use(ctx *hooks.UseCtx) {
	r := ctx.Actor.GetResource(types.ResourceSecondWind)
	if r != nil {
		r.Used++
	}
}
