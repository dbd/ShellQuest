package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveActivateIntent(ctx Ctx, i intent.IntentActivate) ([]events.Event, error) {
	var evts []events.Event
	actor, ok := ctx.ActorLookup(i.TargetActorID)
	if !ok {
		return nil, fmt.Errorf("actor %d not found", i.TargetActorID)
	}

	feat, activatable, err := findActivatable(actor.Features(), i.FeatureInstanceID)
	if err != nil {
		return nil, err
	}

	actx := &hooks.ActivationCtx{
		Actor: actor,
		RNG:   ctx.RNG,
	}

	if err := activatable.CanActivate(actx); err != nil {
		return nil, fmt.Errorf("cannot activate: %w", err)
	}

	result, err := activatable.Activate(actx)
	if err != nil {
		return nil, fmt.Errorf("activation failed: %w", err)
	}
	if result.Cancel {
		return nil, fmt.Errorf("activation cancelled: %s", result.CancelReason)
	}

	if result.Cost > 0 {
		evts = append(evts, events.TurnBudgetSpent{
			ActorID: actor.ID(),
			Cost:    result.Cost,
		})
	}

	evts = append(evts, events.ActivateFeature{
		TargetID:   i.TargetActorID,
		InstanceID: i.FeatureInstanceID,
		Key:        feat.Type(),
	})

	for _, eff := range result.ApplyEffects {
		evts = append(evts, events.ApplyEffect{
			TargetID:        eff.TargetActorID,
			SourceActorID:   i.TargetActorID,
			SourceFeatureID: i.FeatureInstanceID,
			EffectType:      eff.EffectType,
		})
	}

	return evts, nil
}

func findActivatable(features feature.Manager, id types.FeatureInstanceID) (feature.Feature, hooks.Activatable, error) {
	for _, f := range features.All {
		if f.ID() != id {
			continue
		}
		a, ok := f.(hooks.Activatable)
		if !ok {
			return nil, nil, fmt.Errorf("feature %d is not activatable", id)
		}
		return f, a, nil
	}
	return nil, nil, fmt.Errorf("feature %d not found on actor", id)
}
