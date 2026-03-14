package events

import "github.com/dbd/ShellQuest/internal/domain/types"

// Attack records that an attack was made, hit or miss. The reducer is a no-op
// on a miss, but the controller uses this event to open reaction windows (e.g.
// Shield).
type Attack struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
}

func (Attack) EventKind() string {
	return "Attack"
}

// DealDamage records damage applied to an actor after a successful hit or
// effect. The reducer adjusts HP and may emit ActorDied.
type DealDamage struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	Amount     int
	DamageType types.DamageType
}

func (DealDamage) EventKind() string {
	return "Deal Damage"
}

// ActorDied signals that an actor's HP reached zero. Triggers death-save
// mechanics and reaction windows for nearby actors.
type ActorDied struct {
	ActorID types.ActorID
}

func (ActorDied) EventKind() string {
	return "Actor Died"
}

// HitPointsChanged records the net HP delta and the resulting HP total after
// healing or damage is applied.
type HitPointsChanged struct {
	ActorID types.ActorID
	Delta   int
	NewHP   int
}

func (HitPointsChanged) EventKind() string {
	return "Hit Points Changed"
}
