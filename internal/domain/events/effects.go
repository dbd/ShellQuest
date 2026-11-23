package events

import "github.com/dbd/ShellQuest/internal/domain/types"

const TypeApplyEffect = "TypeApplyEffect"

// ApplyEffect adds an effect to an actor. The reducer calls EffectManager.Add,
// which will drop any existing concentration effect if the new one also
// requires concentration.
type ApplyEffect struct {
	TargetID        types.ActorID
	SourceActorID   types.ActorID
	SourceFeatureID types.FeatureInstanceID
	CastInstanceID  types.CastInstanceID
	EffectType      types.EffectType
	Duration        types.Duration
	ClassKey        types.ClassKey
	FeatureParams   map[string]any
}

func (ApplyEffect) EventKind() string {
	return TypeApplyEffect
}

const TypeExpireEffect = "TypeExpireEffect"

// ExpireEffect removes a specific effect from an actor. Emitted by the
// pipeline when TickEffects causes an effect's duration to reach zero, or when
// concentration is broken.
type ExpireEffect struct {
	TargetID         types.ActorID
	SourceActorID    types.ActorID
	SourceFeatureID  types.FeatureInstanceID
	SpawnedFeatureID types.FeatureInstanceID
	CastInstanceID   types.CastInstanceID
	EffectType       types.EffectType
	Reason           string
}

func (ExpireEffect) EventKind() string {
	return TypeExpireEffect
}

const TypeTickEffects = "TypeTickEffects"

// TickEffects advances the effect clock for an actor by one tick. The reducer
// calls EffectManager.Tick and emits ExpireEffect for any effects whose
// duration reaches zero.
type TickEffects struct {
	ActorID types.ActorID
}

func (TickEffects) EventKind() string {
	return TypeTickEffects
}

const TypeDispelEffects = "TypeDispelEffects"

// TickEffects advances the effect clock for an actor by one tick. The reducer
// calls EffectManager.Tick and emits ExpireEffect for any effects whose
// duration reaches zero.
type DispelEffects struct {
	CastInstanceID types.CastInstanceID
}

func (DispelEffects) EventKind() string {
	return TypeDispelEffects
}
