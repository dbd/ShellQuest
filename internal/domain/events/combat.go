package events

import "github.com/dbd/ShellQuest/internal/domain/types"

type Attack struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
}

func (Attack) EventKind() string {
	return "Attack"
}

type DamageDealt struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	Amount     int
	DamageType types.DamageType
}

func (DamageDealt) EventKind() string {
	return "Damage Dealt"
}

type ActorDied struct {
	ActorID types.ActorID
}

func (ActorDied) EventKind() string {
	return "Actor Died"
}

type HitPointsChanged struct {
	ActorID types.ActorID
	Delta   int
	NewHP   int
}

func (HitPointsChanged) EventKind() string {
	return "Hit Points Changed"
}
