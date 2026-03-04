package events

import "github.com/dbd/ShellQuest/internal/domain/types"

type EffectApplied struct {
	TargetID        types.ActorID
	SourceActorID   types.ActorID
	SourceFeatureID types.FeatureInstanceID
	EffectType      types.EffectType
}

func (EffectApplied) EventKind() string {
	return "Effect Applied"
}

type EffectExpired struct {
	TargetID        types.ActorID
	SourceActorID   types.ActorID
	SourceFeatureID types.FeatureInstanceID
	EffectType      types.EffectType
}

func (EffectExpired) EventKind() string {
	return "Effect Expired"
}
