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

// NewActorID generates a new unique actor ID
func NewActorID() ActorID {
	return ActorID(nextActorID.Add(1))
}

// NewActorID generates a new unique actor ID
func NewFeatureInstanceID() FeatureInstanceID {
	return FeatureInstanceID(nextFeatureInstanceID.Add(1))
}

// NewActorID generates a new unique actor ID
func NewClassInstanceID() ClassInstanceID {
	return ClassInstanceID(nextClassInstanceID.Add(1))
}

// NewActorID generates a new unique actor ID
func NewSpellID() SpellID {
	return SpellID(nextSpellID.Add(1))
}

// NewActorID generates a new unique actor ID
func NewItemInstanceID() ItemInstanceID {
	return ItemInstanceID(nextItemInstanceID.Add(1))
}
