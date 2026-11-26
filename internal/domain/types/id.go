package types

import "sync/atomic"

// ActorID uniquely identifies an actor for target references and serialization
type ActorID uint64
type FeatureInstanceID uint64
type ClassInstanceID uint64
type CastInstanceID uint64
type AreaID uint64
type ItemInstanceID uint64

// OperationID identifies one resolution operation. game assigns them; they
// never span a save, so they aren't saved.
type OperationID uint64

const InvalidFeatureInstanceID FeatureInstanceID = 0
const InvalidActorID ActorID = 0
const InvalidClassInstanceID ClassInstanceID = 0
const InvalidCastInstanceID CastInstanceID = 0
const InvalidItemInstanceID ItemInstanceID = 0

var nextActorID atomic.Int64
var nextFeatureInstanceID atomic.Int64
var nextClassInstanceID atomic.Int64
var nextCastInstanceID atomic.Int64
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
func NewCastInstanceID() CastInstanceID {
	return CastInstanceID(nextCastInstanceID.Add(1))
}

// NewItemInstanceID generates a new unique item instance ID.
func NewItemInstanceID() ItemInstanceID {
	return ItemInstanceID(nextItemInstanceID.Add(1))
}

// NewItemInstanceID generates a new unique item instance ID.
func NewAreaID() AreaID {
	return AreaID(nextAreaID.Add(1))
}

func CurrentIDCounters() (actor, featureInstance, classInstance, spell, itemInstance, area uint64) {
	return uint64(nextActorID.Load()),
		uint64(nextFeatureInstanceID.Load()),
		uint64(nextClassInstanceID.Load()),
		uint64(nextCastInstanceID.Load()),
		uint64(nextItemInstanceID.Load()),
		uint64(nextAreaID.Load())
}

func RestoreIDCounters(actor, featureInstance, classInstance, spell, itemInstance, area uint64) {
	nextActorID.Store(int64(actor))
	nextFeatureInstanceID.Store(int64(featureInstance))
	nextClassInstanceID.Store(int64(classInstance))
	nextCastInstanceID.Store(int64(spell))
	nextItemInstanceID.Store(int64(itemInstance))
	nextAreaID.Store(int64(area))
}
