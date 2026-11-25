package state

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func reduceApplyEffect(s *State, ev events.ApplyEffect) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return nil
	}
	eff := &types.Effect{
		Type:            ev.EffectType,
		ActorSourceID:   ev.SourceActorID,
		FeatureSourceID: ev.SourceFeatureID,
		Duration:        ev.Duration,
		CastInstanceID:  ev.CastInstanceID,
	}
	featureKey, ok := effect.FeatureTypeKeyForEffect(ev.EffectType)
	var f feature.Feature
	var err error
	if ok {
		f, err = s.Features.NewWithParams(featureKey, ev.FeatureParams, feature.Ctx{OwnerID: ev.TargetID, ClassKey: ev.ClassKey, CastInstanceID: ev.CastInstanceID})
		if err != nil {
			//trace log the error eventually
			return nil
		}
		eff.FeatureInstanceID = f.ID()
	}
	err = a.addEffect(eff)
	if err == nil && f != nil {
		a.addFeature(f)

	}
	effTypes, ok := effect.EffectTypesForEffect(ev.EffectType)
	if ok {
		derived := make([]events.Event, 0, len(effTypes))
		for _, et := range effTypes {
			derived = append(derived, events.ApplyEffect{
				TargetID:        ev.TargetID,
				SourceActorID:   ev.SourceActorID,
				SourceFeatureID: ev.SourceFeatureID,
				Duration:        ev.Duration,
				CastInstanceID:  ev.CastInstanceID,
				EffectType:      et,
			})
		}
		return derived
	}
	return nil
}

func reduceExpireEffect(s *State, ev events.ExpireEffect) []events.Event {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return nil
	}
	removed := false
	// This feature was created by an effect
	if ev.SpawnedFeatureID != types.InvalidFeatureInstanceID {
		for _, eff := range a.effects.All() {
			if eff.FeatureInstanceID == ev.SpawnedFeatureID {
				a.removeFeature(ev.SpawnedFeatureID)
				a.removeEffect(eff.Type)
				removed = true
			}
		}
		// the feature had no effect so just remove it
		if !removed {
			a.removeFeature(ev.SpawnedFeatureID)
		}
	}
	// passed an effect and dispel all feature
	if ev.EffectType != "" {
		eff := a.effects.Get(ev.EffectType)
		if eff != nil {
			if eff.FeatureInstanceID != types.InvalidFeatureInstanceID {
				a.removeFeature(eff.FeatureInstanceID)
			}
			a.removeEffect(eff.Type)
		}
	}
	// dispel concentration
	if ev.EffectType == types.EffectConcentrating {
		return []events.Event{events.DispelEffects{
			CastInstanceID: ev.CastInstanceID,
		}}
	}
	return nil
}

func reduceTickEffects(s *State, ev events.TickEffects) []events.Event {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return nil
	}
	exps := a.tickEffects()
	for _, exp := range exps {
		if exp.FeatureInstanceID != types.InvalidFeatureInstanceID {
			a.removeFeature(exp.FeatureInstanceID)
		}
		a.removeEffect(exp.Type)
	}
	return nil
}

func reduceDispelEffects(s *State, ev events.DispelEffects) []events.Event {
	// Every effect that didn't come from a spell has cast ID 0.
	if ev.CastInstanceID == types.InvalidCastInstanceID {
		return nil
	}
	derived := []events.Event{}
	for _, a := range s.Actors {
		for _, eff := range a.effects.GetByCastInstanceID(ev.CastInstanceID) {
			derived = append(derived, events.ExpireEffect{
				TargetID:         a.ID(),
				SpawnedFeatureID: eff.FeatureInstanceID,
				CastInstanceID:   ev.CastInstanceID,
				EffectType:       eff.Type,
			})
		}
	}
	return derived
}
