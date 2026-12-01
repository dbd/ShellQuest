package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// OpportunityAttack implements the OpportunityAttack feature
type OpportunityAttack struct {
	id types.FeatureInstanceID
}

var _ hooks.Reaction = (*OpportunityAttack)(nil)

// NewOpportunityAttack creates a new OpportunityAttack feature instance
func NewOpportunityAttack() *OpportunityAttack {
	return &OpportunityAttack{
		id: types.NewFeatureInstanceID(),
	}
}

// Type returns the feature type
func (f *OpportunityAttack) Type() types.FeatureKey {
	return types.FeatureOpportunityAttack
}

// ID returns the instance ID
func (f *OpportunityAttack) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *OpportunityAttack) Name() string {
	return "Opportunity Attack"
}

// ReactionSpecs returns details for a reaction. TriggerLeavesReach covers the
// whole SRD condition, including that a disengaged mover doesn't provoke.
func (f *OpportunityAttack) ReactionSpecs(*hooks.ReactionCtx) []hooks.ReactionSpec {
	return []hooks.ReactionSpec{{
		FeatureInstanceID: f.id,
		Name:              f.Name(),
		Description:       "Attack a creature that leaves your reach",
		Trigger:           types.TriggerLeavesReach,
	}}
}
func (f *OpportunityAttack) ToParams() types.Params {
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
	}
}

// CanReact has no conditions beyond the trigger and the reaction budget.
func (f *OpportunityAttack) CanReact(*hooks.ReactionCtx) error { return nil }

// React grants one attack against the mover. The reaction pays for it, so the
// attack has no cost.
func (f *OpportunityAttack) React(ctx *hooks.ReactionCtx) (hooks.ReactionResult, error) {
	return hooks.ReactionResult{
		Next: []intent.Intent{intent.IntentAttack{
			AttackerID: ctx.ReactorActorID,
			DefenderID: ctx.InitiatorActorID,
		}},
	}, nil
}
