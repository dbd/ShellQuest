package events

import "github.com/dbd/ShellQuest/internal/domain/types"

type FeatureGranted struct {
	TargetID       types.ActorID
	SourceActorID  types.ActorID
	SourceEffectID types.FeatureInstanceID

	InstanceID types.FeatureInstanceID
	Key        types.FeatureKey
}

func (FeatureGranted) EventKind() string {
	return "Feature Granted"
}

type FeatureRemoved struct {
	TargetID   types.ActorID
	InstanceID types.FeatureInstanceID
}

func (FeatureRemoved) EventKind() string {
	return "Feature Removed"
}
