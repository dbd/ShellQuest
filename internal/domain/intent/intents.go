package intent

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// EffectIntent represents a request to apply an effect to an actor
type IntentEffect struct {
	TargetActorID types.ActorID
	EffectType    types.EffectType
	Duration      int                     // turns (-1 for indefinite)
	Source        types.FeatureInstanceID // types.FeatureInstanceID as uint64
	Params        map[string]interface{}
}

// DamageIntent represents a request to deal direct damage
type IntentDamage struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	BaseDamage int
	DamageType types.DamageType
	Tags       types.Tags
}

// CapabilitiesIntent represents a request request to update capabilties
type IntentCapabilities struct {
	TargetActorID types.ActorID
	Tags          types.Tags
}

type IntentFeatureGrant struct {
	TargetActorID types.ActorID

	TypeKey types.EffectType

	Params map[string]any
	Unique bool
	Source string
}

// EffectIntent represents a request to apply an effect to an actor
type IntentAttack struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	BaseDamage int
	DamageType types.DamageType
	Cost       types.ActionCost
	Params     map[string]interface{}
}

type IntentActivate struct {
	TargetActorID     types.ActorID
	FeatureInstanceID types.FeatureInstanceID
}
