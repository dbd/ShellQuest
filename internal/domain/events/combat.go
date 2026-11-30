package events

import "github.com/dbd/ShellQuest/internal/domain/types"

const TypeAttack = "TypeAttack"

// Attack records that an attack was rolled. Whether it hits is decided after
// its reaction window, by the attack-roll stage nested under OperationID, so a
// reaction such as Shield can still change the outcome. Cost is what the
// attack was paid with; an attack a reaction granted, or a spell attack, has
// none.
type Attack struct {
	OperationID types.OperationID
	AttackerID  types.ActorID
	DefenderID  types.ActorID
	Cost        []types.ActionCost
	Roll        types.RollOutcome
}

func (Attack) EventKind() string {
	return TypeAttack
}

const TypeDealDamage = "TypeDealDamage"

// DealDamage records damage applied to an actor after a successful hit or
// effect. The reducer adjusts HP and may emit ActorDied.
type DealDamage struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	Amount     int
	DamageType types.DamageType
}

func (DealDamage) EventKind() string {
	return TypeDealDamage
}

const TypeHealDamage = "TypeHealDamage"

// DealDamage records damage applied to an actor after a successful hit or
// effect. The reducer adjusts HP and may emit ActorDied.
type HealDamage struct {
	SourceID types.ActorID
	TargetID types.ActorID
	Amount   int
}

func (HealDamage) EventKind() string {
	return TypeHealDamage
}

const TypeActorDied = "TypeActorDied"

// ActorDied signals that an actor's HP reached zero. Triggers death-save
// mechanics and reaction windows for nearby actors.
type ActorDied struct {
	ActorID types.ActorID
}

func (ActorDied) EventKind() string {
	return TypeActorDied
}

const TypeHitPointsChanged = "TypeHitPointsChanged"

// HitPointsChanged records the net HP delta and the resulting HP total after
// healing or damage is applied.
type HitPointsChanged struct {
	ActorID types.ActorID
	Delta   int
	NewHP   int
}

func (HitPointsChanged) EventKind() string {
	return TypeHitPointsChanged
}

const TypeTargeted = "TypeTargeted"

// HitPointsChanged records the net HP delta and the resulting HP total after
// healing or damage is applied.
type Targeted struct {
	SourceActorID types.ActorID
	TargetActorID types.ActorID
}

func (Targeted) EventKind() string {
	return TypeTargeted
}

const TypeSavingThrow = "TypeSavingThrow"

type SavingThrow struct {
	ActorID types.ActorID
	Stat    types.Stat
	DC      int
	Roll    int
	Total   int
	Success bool
}

func (SavingThrow) EventKind() string {
	return TypeSavingThrow
}
