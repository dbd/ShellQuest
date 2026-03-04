package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func reduceEffectApplied(s *State, ev events.EffectApplied) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	a.addEffect(types.Effect{
		Type:            ev.EffectType,
		ActorSourceID:   ev.SourceActorID,
		FeatureSourceID: ev.SourceFeatureID,
	})
}

func reduceEffectExpired(s *State, ev events.EffectExpired) {
	a := actorFor(s, ev.TargetID)
	if a == nil {
		return
	}
	a.removeEffect(ev.EffectType)
}
