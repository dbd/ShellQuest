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
	eff := types.Effect{
		Type:            ev.EffectType,
		ActorSourceID:   ev.SourceActorID,
		FeatureSourceID: ev.SourceFeatureID,
		Duration:        ev.Duration,
		CastInstanceID:  ev.CastInstanceID,
	}
	featureKey, ok := effect.FeatureTypeKeyForEffect(ev.EffectType)
	if ok {
		feature, err := s.Features.NewWithParams(featureKey, nil, feature.Ctx{OwnerID: ev.TargetID})
		if err != nil {
			//trace log the error eventually
			return nil
		}
		a.addFeature(feature)
		eff.FeatureInstanceID = feature.ID()
	}
	a.addEffect(eff)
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
	if ev.SpawnedFeatureID != types.InvalidFeatureInstanceID {
		for _, eff := range a.effects.All() {
			if eff.FeatureInstanceID == ev.SpawnedFeatureID {
				a.removeFeature(ev.SpawnedFeatureID)
				a.removeEffect(eff.Type)
			}
		}
	}
	if ev.EffectType != "" {
		a.removeEffect(ev.EffectType)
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
		if exp.FeatureInstanceID >= types.InvalidFeatureInstanceID {
			a.removeFeature(exp.FeatureInstanceID)
		}
		a.removeEffect(exp.Type)
	}
	return nil
}
