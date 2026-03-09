package events

import "github.com/dbd/ShellQuest/internal/domain/types"

type ApplyEffect struct {
	TargetID        types.ActorID
	SourceActorID   types.ActorID
	SourceFeatureID types.FeatureInstanceID
	EffectType      types.EffectType
}

func (ApplyEffect) EventKind() string {
	return "Apply Effect"
}

type ExpireEffect struct {
	TargetID        types.ActorID
	SourceActorID   types.ActorID
	SourceFeatureID types.FeatureInstanceID
	EffectType      types.EffectType
}

func (ExpireEffect) EventKind() string {
	return "Expire Effect"
}

type TickEffects struct {
	ActorID types.ActorID
}

func (TickEffects) EventKind() string {
	return "Tick Effects"
}
