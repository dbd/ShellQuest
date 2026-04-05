package state

import (
	"github.com/dbd/ShellQuest/internal/domain/effect"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func reduceApplyEffect(s *State, ev events.ApplyEffect) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	eff := types.Effect{
		Type:            ev.EffectType,
		ActorSourceID:   ev.SourceActorID,
		FeatureSourceID: ev.SourceFeatureID,
		Duration:        ev.Duration,
	}
	featureKey, ok := effect.FeatureTypeKeyForEffect(ev.EffectType)
	if ok {
		feature, err := s.Features.NewWithParams(featureKey, nil, feature.Ctx{OwnerID: ev.TargetID})
		if err != nil {
			//trace log the error eventually
			return
		}
		a.addFeature(feature)
		eff.FeatureInstanceID = feature.ID()
	}
	a.addEffect(eff)
}

func reduceExpireEffect(s *State, ev events.ExpireEffect) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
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
}

func reduceTickEffects(s *State, ev events.TickEffects) {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return
	}
	exps := a.tickEffects()
	for _, exp := range exps {
		if exp.FeatureInstanceID >= types.InvalidFeatureInstanceID {
			a.removeFeature(exp.FeatureInstanceID)
		}
		a.removeEffect(exp.Type)
	}
}
