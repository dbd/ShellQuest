package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveActivateIntent(ctx Ctx, i intent.IntentActivate) ([]events.Event, error) {
	var evts []events.Event
	if ctx.ActivatorLookup == nil {
		return nil, fmt.Errorf("ctx is missing ActivatorLookup")
	}
	actor, ok := ctx.ActivatorLookup(i.TargetActorID)
	if !ok {
		return nil, fmt.Errorf("actor %d not found", i.TargetActorID)
	}

	feat, activatable, err := findActivatable(actor, i.FeatureInstanceID)
	if err != nil {
		return nil, err
	}

	budget := actor.TurnBudget()
	actx := &hooks.ActivationCtx{
		Actor: actor,
		Turn: &hooks.TurnCtx{
			Actor:        actor,
			UsedAttack:   budget.AttacksUsed > 0,
			UsedMovement: budget.MovementUsed > 0,
		},
		RNG: ctx.RNG,
	}
	if ctrl, ok := ctx.ControllerLookup(actor.ID()); ok {
		actx.Prompter = ctrl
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
			ClassKey:        eff.ClassKey,
			Duration:        eff.Duration,
		})
	}
	for _, heal := range result.HealIntent {
		evts = append(evts, events.HealDamage{
			TargetID: actor.ID(),
			Amount:   heal.Base + heal.Dice.Roll(ctx.RNG),
		})
	}

	for _, lu := range result.LevelUpIntents {
		spec, ok := registry.GlobalRegistry.Classes.Get(lu.ClassKey)
		if !ok {
			return nil, fmt.Errorf("unknown class key: %s", lu.ClassKey)
		}
		roll := spec.HitDie.Roll(ctx.RNG)
		hpGain := roll + actor.Stats().Modifier(types.Constitution)
		if hpGain < 1 {
			hpGain = 1
		}
		evts = append(evts, events.ClassLevelGained{
			ActorID:  lu.ActorID,
			ClassKey: lu.ClassKey,
			HPGain:   hpGain,
		})
	}

	if result.Dispel {
		evts = append(evts, events.ExpireEffect{
			TargetID:         actor.ID(),
			SpawnedFeatureID: feat.ID(),
		})

	}

	return evts, nil
}

func findActivatable(activator Activator, id types.FeatureInstanceID) (feature.Feature, hooks.Activatable, error) {
	for _, a := range hooks.Of[hooks.Activatable](activator.Hooks()) {
		if a.ID() != id {
			continue
		}
		f, ok := a.(feature.Feature)
		if !ok {
			return nil, nil, fmt.Errorf("feature %d is not activatable", id)
		}
		return f, a, nil
	}
	return nil, nil, fmt.Errorf("feature %d not found on actor", id)
}
