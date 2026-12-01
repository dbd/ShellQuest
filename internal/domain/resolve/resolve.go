package resolve

import (
	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

type RNG interface {
	Roll(sides int) int
}

type Combatant interface {
	types.Combatant
	rules.Equipper
	Roller
	Equipment() types.ActorEquipment
	Inventory() types.Inventory
	HasAnyEffect(e []types.EffectType) bool
}

type Activator interface {
	hooks.ActivationActor
	hooks.TurnActor
	Stats() types.Stats
	TurnBudget() types.TurnBudget
	HasAnyEffect(e []types.EffectType) bool
	IsDead() bool
	Hooks() []hooks.Feature
}

type Hoarder interface {
	types.ActorIdentity
	Equipment() types.ActorEquipment
	Inventory() types.Inventory
}

type Reactor interface {
	PreparedSpellEntries() []types.PreparedSpellEntry
	hooks.ReactionActor
	Hooks() []hooks.Feature
	HasAnyEffect(e []types.EffectType) bool
	IsDead() bool
	TurnBudget() types.TurnBudget
	SpellSlotsRemaining() [10]int
	PreparedSpells() []types.SpellKey
}

type Roller interface {
	types.Classer
	Hooks() []hooks.Feature
}

// TurnActor is an actor whose turn starts or ends.
type TurnActor interface {
	types.ActorIdentity
	hooks.TurnActor
	TurnBudget() types.TurnBudget
	Hooks() []hooks.Feature
}

type Caster interface {
	Combatant
	SpellClass(key types.SpellKey) ([]types.ClassKey, bool)
	SpellSlotsRemaining() [10]int
	PreparedSpells() []types.SpellKey
	TotalLevel() int
}

// Ctx is what a resolver runs with. Sink is the operation's span, and
// OperationID identifies the operation being resolved.
type Ctx struct {
	RNG              RNG
	Sink             trace.Sink
	OperationID      types.OperationID
	World            *world.World
	CombatantLookup  func(id types.ActorID) (Combatant, bool)
	ActivatorLookup  func(id types.ActorID) (Activator, bool)
	HoarderLookup    func(id types.ActorID) (Hoarder, bool)
	ReactorLookup    func(id types.ActorID) (Reactor, bool)
	ControllerLookup func(id types.ActorID) (controller.Controller, bool)
	TurnActorLookup  func(id types.ActorID) (TurnActor, bool)
	CasterLookup     func(id types.ActorID) (Caster, bool)
}
