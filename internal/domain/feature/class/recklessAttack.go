package class

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// RecklessAttack implements the Barbarian's RecklessAttack class feature
type RecklessAttack struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
}

// NewRecklessAttack creates a new RecklessAttack feature instance
func NewRecklessAttack(ck types.ClassKey) *feature.Feature {
	var f feature.Feature = &RecklessAttack{
		id:       types.NewFeatureInstanceID(),
		classKey: ck,
	}
	return &f
}

// Type returns the feature type
func (f *RecklessAttack) Type() types.FeatureKey {
	return types.FeatureRecklessAttack
}

// ID returns the instance ID
func (f *RecklessAttack) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *RecklessAttack) Name() string {
	return "RecklessAttack"
}

// Priority returns execution priority (default)
func (f *RecklessAttack) Priority() int {
	return 0
}

// ClassKey returns the class key
func (f *RecklessAttack) ClassKey() types.ClassKey {
	return f.classKey
}

func (f *RecklessAttack) ToParams() types.Params {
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
			Default: "class.barbarian",
			Hint:    types.HintString,
			Get:     func() any { return f.classKey },
			Set:     func(v any) { f.classKey = types.ClassKeyFromString(v.(string)) },
		},
	}

	return params
}

func (f *RecklessAttack) ActivationSpec(a types.ActorIdentity) hooks.ActivationSpec {
	desc := "Attack with no concern for defense. ADV with attacks using STR, ADV against when attacked."

	return hooks.ActivationSpec{
		Key:  f.id,
		Name: "Reckless Attack",
		Cost: types.CostFree,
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

// Cost returns the action economy cost of activating RecklessAttack.
func (f *RecklessAttack) Cost() types.ActionCost {
	return types.CostFree
}

// CanActivate returns an error if RecklessAttack can't be activated.
func (f *RecklessAttack) CanActivate(ctx *hooks.ActivationCtx) error {
	if ctx.Turn.UsedAttack {
		return fmt.Errorf("can only declare reckless attack on first attack of the turn")
	}
	return nil
}

// Activate returns an intent to apply EffectRecklessAttacking to the actor.
func (f *RecklessAttack) Activate(ctx *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	result := hooks.ActivationResult{
		Cost: f.Cost(),
		ApplyEffects: []intent.IntentEffect{
			{
				TargetActorID: ctx.Actor.ID(),
				EffectType:    types.EffectRecklessAttacking,
				Duration:      1,
				Source:        f.id,
				Params:        nil,
			},
		},
	}

	return result, nil
}

func (f *RecklessAttack) Use() {}
