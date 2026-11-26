package feature

import (
	"fmt"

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

// CanReact allows an Opportunity Attack when the mover was within reach before
// the move and isn't after it. A mover who took the Disengage action provokes
// nothing.
func (f *OpportunityAttack) CanReact(ctx *hooks.ReactionCtx) error {
	if ctx.Trigger != types.TriggerAfterMove {
		return fmt.Errorf("opportunity attack: trigger %v is not a move", ctx.Trigger)
	}
	if ctx.Initiator == nil {
		return fmt.Errorf("opportunity attack: no mover")
	}
	if ctx.Initiator.HasEffect(types.EffectDisengaged) {
		return fmt.Errorf("opportunity attack: mover is disengaged")
	}
	if !ctx.InitiatorFromPos.IsAdjacent8(ctx.ReactorPos) || ctx.InitiatorPos.IsAdjacent8(ctx.ReactorPos) {
		return fmt.Errorf("opportunity attack: mover did not leave reach")
	}
	return nil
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
