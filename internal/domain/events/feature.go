package events

import "github.com/dbd/ShellQuest/internal/domain/types"

type GrantFeature struct {
	TargetID       types.ActorID
	SourceActorID  types.ActorID
	SourceEffectID types.FeatureInstanceID

	InstanceID types.FeatureInstanceID
	Key        types.FeatureKey
}

func (GrantFeature) EventKind() string {
	return "Grant Feature"
}

type RemoveFeature struct {
	TargetID   types.ActorID
	InstanceID types.FeatureInstanceID
}

func (RemoveFeature) EventKind() string {
	return "Remove Feature"
}

type ActivateFeature struct {
	TargetID      types.ActorID
	SourceActorID types.ActorID

	InstanceID types.FeatureInstanceID
	Key        types.FeatureKey
}

func (ActivateFeature) EventKind() string {
	return "Activate Feature"
}
