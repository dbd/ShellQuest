package events

import "github.com/dbd/ShellQuest/internal/domain/types"

const TypeGrantFeature = "TypeGrantFeature"

// GrantFeature adds a feature instance to an actor. Typically emitted by an
// effect's spawn logic (e.g. Raging grants the Raging feature) or by class
// progression.
type GrantFeature struct {
	TargetID      types.ActorID
	SourceActorID types.ActorID

	Key      types.FeatureKey
	ClassKey types.ClassKey
	Params   map[string]any
}

func (GrantFeature) EventKind() string {
	return TypeGrantFeature
}

const TypeRemoveFeature = "TypeRemoveFeature"

// RemoveFeature removes a feature instance from an actor by its InstanceID.
// Emitted when an effect expires and its spawned features must be cleaned up.
type RemoveFeature struct {
	TargetID   types.ActorID
	InstanceID types.FeatureInstanceID
}

func (RemoveFeature) EventKind() string {
	return TypeRemoveFeature
}

const TypeActivateFeature = "TypeActivateFeature"

// ActivateFeature records that a feature was used on a turn, allowing the
// reducer to mark it as spent and enforce once-per-turn or limited-use rules.
type ActivateFeature struct {
	TargetID      types.ActorID
	SourceActorID types.ActorID

	InstanceID types.FeatureInstanceID
	Key        types.FeatureKey
}

func (ActivateFeature) EventKind() string {
	return TypeActivateFeature
}
