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
	BeforeAttackHooks() []hooks.BeforeAttack
	OnHitHooks() []hooks.OnHit
	BeforeDamageHooks() []hooks.BeforeDamage
	ModifyAttackingDamageHooks() []hooks.ModifyAttackingDamage
	ModifyIncomingDamageHooks() []hooks.ModifyIncomingDamage
	AfterDamageHooks() []hooks.AfterDamage
	HasAnyEffect(e []types.EffectType) bool
	ModifyACHooks() []hooks.ModifyAC
	ConcentrationHook() hooks.ConcentrationCheck
}

type Activator interface {
	types.Progressor
	ActivatablesHooks() []hooks.Activatable
}

type Hoarder interface {
	types.ActorIdentity
	Equipment() types.ActorEquipment
	Inventory() types.Inventory
}

type Reactor interface {
	types.ActorIdentity
	ReactionHooks() []hooks.Reaction
	HasEffect(e types.EffectType) bool
	HasAnyEffect(e []types.EffectType) bool
	TurnBudget() types.TurnBudget
}

type Roller interface {
	types.ActorIdentity
	BeforeRollHooks() []hooks.BeforeRoll
	ModifyRollHooks() []hooks.ModifyRoll
	AfterRollHooks() []hooks.AfterRoll
}

type TurnEnder interface {
	types.ActorIdentity
	hooks.TurnActor
	OnTurnEndHooks() []hooks.OnTurnEnd
	DispelHooks() []hooks.Dispel
}

type Caster interface {
	Combatant
	SpellClass(key types.SpellKey) ([]types.ClassKey, bool)
	SpellSlotsRemaining() [10]int
	PreparedSpells() []types.SpellKey
	TotalLevel() int
}

type Ctx struct {
	RNG              RNG
	Sink             trace.Sink
	World            *world.World
	CombatantLookup  func(id types.ActorID) (Combatant, bool)
	ActivatorLookup  func(id types.ActorID) (Activator, bool)
	HoarderLookup    func(id types.ActorID) (Hoarder, bool)
	ActorPosLookup   func(id types.ActorID) (types.Pos, bool)
	ReactorLookup    func(id types.ActorID) (Reactor, bool)
	ControllerLookup func(id types.ActorID) (controller.Controller, bool)
	TurnEnderLookup  func(id types.ActorID) (TurnEnder, bool)
	CasterLookup     func(id types.ActorID) (Caster, bool)
}
