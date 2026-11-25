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

// Rage implements the Barbarian's Rage class feature
type Rage struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
}

var (
	_ hooks.Activatable = (*Rage)(nil)
	_ hooks.OnRest      = (*Rage)(nil)
)

// NewRage creates a new Rage feature instance
func NewRage(ctx feature.Ctx) feature.Feature {
	return &Rage{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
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

// ClassKey returns the class key
func (f *Rage) ClassKey() types.ClassKey {
	return f.classKey
}

func (f *Rage) ToParams() types.Params {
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

func (f *Rage) ActivationSpec(a types.ActorIdentity) hooks.ActivationSpec {
	desc := "Enter a rage to increase damage dealt and decrease damage take"

	return hooks.ActivationSpec{
		Key:  f.id,
		Name: "Rage",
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

// Cost returns the action economy cost of activating Rage.
func (f *Rage) Cost() types.ActionCost {
	// Check uses remaining
	return types.CostBonusAction
}

// CanActivate returns an error if the actor is already raging, wears Heavy
// armor, or has no rage uses remaining. While raging, Raging offers the
// extension instead.
func (f *Rage) CanActivate(ctx *hooks.ActivationCtx) error {
	if ctx.Actor.HasEffect(types.EffectRaging) {
		return fmt.Errorf("rage: already raging")
	}
	if a := ctx.Actor.EquippedArmor(); a != nil && a.Category() == types.ArmorCategoryHeavy {
		return fmt.Errorf("rage: wearing heavy armor")
	}
	r := ctx.Actor.GetResource(types.ResourceRage)
	if r == nil {
		return fmt.Errorf("rage: resource not found")
	}
	if r.Used >= r.Uses {
		return fmt.Errorf("rage: no uses remaining")
	}
	return nil
}

// Activate returns an intent to apply EffectRaging to the actor.
func (f *Rage) Activate(ctx *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	result := hooks.ActivationResult{
		Cost: f.Cost(),
		ApplyEffects: []intent.IntentEffect{
			{
				TargetActorID: ctx.Actor.ID(),
				EffectType:    types.EffectRaging,
				Duration:      types.DurationIndefinite,
				Source:        f.id,
				ClassKey:      f.classKey,
				Params:        nil,
			},
		},
	}

	return result, nil
}

// OnRest refreshes rage uses after a rest, based on barbarian class level.
func (f *Rage) OnRest(ctx *hooks.RestCtx) error {
	if ctx.LongRest {
		r := ctx.Actor.GetResource(types.ResourceRage)
		if r == nil {
			return fmt.Errorf("rage: resource not found")
		}
		r.Uses = rules.ResourceCapacity(types.ResourceRage, ctx.Actor.ClassLevel(f.classKey))
		r.Used = 0
	}
	return nil
}

// Use decrements remaining rage uses after activation.
func (f *Rage) Use(ctx *hooks.UseCtx) {
	r := ctx.Actor.GetResource(types.ResourceRage)
	if r != nil {
		r.Used++
	}
}
