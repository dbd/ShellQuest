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

// Priority returns execution priority (default)
func (f *OpportunityAttack) Priority() int {
	return 0
}

// ReactionSpec returns details for a reaction
func (f *OpportunityAttack) ReactionSpec() hooks.ReactionSpec {
	return hooks.ReactionSpec{
		FeatureInstanceID: f.id,
		Name:              f.Name(),
		Description:       "Attack a mover than leaves your threatened area",
		Trigger:           types.TriggerAfterMove,
	}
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

func (f *OpportunityAttack) React(ctx *hooks.ReactionCtx) (hooks.ReactionResult, error) {
	if ctx.Trigger != types.TriggerAfterMove {
		return hooks.ReactionResult{Cancel: true}, nil
	}
	return hooks.ReactionResult{
		AttackIntent: []intent.IntentAttack{
			{
				AttackerID: ctx.ReactorActorID,
				DefenderID: ctx.InitiatorActorID,
				Cost:       types.CostReaction,
			},
		},
	}, nil
}
