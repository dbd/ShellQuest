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
	}
	featureKey, ok := effect.FeatureTypeKeyForEffect(ev.EffectType)
	if ok {
		feature, err := s.Features.NewWithParams(featureKey, types.NewFeatureInstanceID(), nil, feature.Ctx{OwnerID: ev.TargetID})
		if err != nil {
			//trace log the error eventually
			return
		}
		a.addFeature(feature)
		eff.FeatureInstanceID = feature.ID()
	}
	err := a.addEffect(eff)
	if err != nil {
		// log later
		return
	}
}

func reduceExpireEffect(s *State, ev events.ExpireEffect) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	a.removeEffect(ev.EffectType)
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
