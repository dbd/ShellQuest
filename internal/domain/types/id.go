package types

import "sync/atomic"

// ActorID uniquely identifies an actor for target references and serialization
type ActorID uint64
type FeatureInstanceID uint64
type ClassInstanceID uint64
type SpellID uint64
type AreaID uint64
type ItemInstanceID uint64

const InvalidFeatureInstanceID FeatureInstanceID = 1
const InvalidActorID ActorID = 1
const InvalidClassInstanceID ClassInstanceID = 1
const InvalidSpellID SpellID = 1
const InvalidItemInstanceID ItemInstanceID = 1

var nextActorID atomic.Int64
var nextFeatureInstanceID atomic.Int64
var nextClassInstanceID atomic.Int64
var nextSpellID atomic.Int64
var nextItemInstanceID atomic.Int64
var nextAreaID atomic.Int64

// NewActorID generates a new unique actor ID
func NewActorID() ActorID {
	return ActorID(nextActorID.Add(1))
}

// NewFeatureInstanceID generates a new unique feature instance ID.
func NewFeatureInstanceID() FeatureInstanceID {
	return FeatureInstanceID(nextFeatureInstanceID.Add(1))
}

// NewClassInstanceID generates a new unique class instance ID.
func NewClassInstanceID() ClassInstanceID {
	return ClassInstanceID(nextClassInstanceID.Add(1))
}

// NewSpellID generates a new unique spell ID.
func NewSpellID() SpellID {
	return SpellID(nextSpellID.Add(1))
}

// NewItemInstanceID generates a new unique item instance ID.
func NewItemInstanceID() ItemInstanceID {
	return ItemInstanceID(nextItemInstanceID.Add(1))
}

// NewItemInstanceID generates a new unique item instance ID.
func NewAreaID() AreaID {
	return AreaID(nextAreaID.Add(1))
}
