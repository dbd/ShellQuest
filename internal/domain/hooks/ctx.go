package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// ActionCtx holds context for action resolution.
// Uses ActorIdentity (just ID) since action validation only needs actor identification.
type ActionCtx struct {
	Actor types.ActorIdentity // Minimal interface - only needs ID()
	Type  types.ActionType

	ConsumeAction   bool
	ConsumeBonus    bool
	ConsumeReaction bool
	MoveCost        int // Number of movement actions to consume (0 for most, 1 for Move action)

	TargetActor types.ActorID
	TargetPos   types.Pos // For movement actions
	Tags        types.Tags

	// For ActionActivate
	ActivationKey types.FeatureInstanceID // Which ability/power to activate
	SelectionKey  string                  // For choice features (subclass, feat, etc.)

	// For ActionCast
	SpellKey     string               // types.SpellKey (string to avoid import cycle)
	SpellLevel   int                  // Slot level for upcast
	SpellSource  types.SpellSourceKey // Which spellcasting source
	SpellTargets []types.ActorID      // For multi-target spells

	Cancel       bool
	CancelReason string
}

// AttackCtx holds context for attack resolution.
// Uses types.AttackerProgressor (Attacker + Progressor) for features that may need class level.
// Uses types.Defender (ID, IsDead, TakeDamage) for the target.
type AttackCtx struct {
	Attacker types.AttackerProgressor // Composes Attacker + Progressor (features may need ClassLevel)
	Defender types.Combatant          // Minimal interface - ID(), IsDead()
	Tags     types.Tags
	Rng      RNG
	Roll     *roll.Context
	Cost     []types.ActionCost

	Cancel       bool
	CancelReason string
}

// DamageCtx holds context for damage resolution.
// Uses types.AttackerProgressor (Attacker + Progressor) for features that scale by class level.
type DamageCtx struct {
	Attacker types.AttackerProgressor // Composes Attacker + Progressor (for scaling features)
	Defender types.Combatant          // Minimal interface - ID(), IsDead()
	Tags     types.Tags
	Rng      RNG

	Dice       dice.Dice
	Rolls      []int
	BaseDamage int
	Damage     int
	DamageType types.DamageType

	// Control flags
	Cancel       bool
	CancelReason string
	ConvertTo    types.DamageType
	Advantage    bool
	Disadvantage bool

	// Result
	ActualDamage int
	Natural20    bool

	// Custom data
	Data map[string]any
}

// TurnCtx holds context for turn events.
// Uses TurnActor (ID, BaseMove) for movement calculation.
type TurnCtx struct {
	Actor              TurnActor // Minimal interface - ID(), BaseMove()
	Turn               int
	MovePoints         types.DistanceTiles // Movement distance remaining in tiles (BaseMove / 5 for feet to tiles)
	ActionPoints       int
	AttackActionPoints int
	BonusActionPoints  int
	CanAct             bool
	CanReact           bool
	CanMove            bool
	UsedAttack         bool
	UsedMovement       bool
}

// RestCtx holds context for rest events.
type RestCtx struct {
	Actor    types.Rester
	LongRest bool
}

// EventOwner is the actor that owns an OnEvent feature.
type EventOwner interface {
	types.ActorIdentity
	HasEffect(types.EffectType) bool
}

// EventCtx holds context for OnEvent hooks.
type EventCtx struct {
	Event events.Event
	Owner EventOwner
}

// DispelResult carries the outcome of a feature dispel attempt.
type DispelResult struct {
	FeatureInstanceID types.FeatureInstanceID
	Reason            string
}

// KillCtx holds context for kill events.
// Uses ActorIdentity (just ID) for both killer and victim.
type KillCtx struct {
	Killer types.ActorIdentity // Minimal interface - only needs ID()
	Victim types.ActorIdentity // Minimal interface - only needs ID()
}

// TargetCtx holds context for target validation.
// Used by BeforeTarget hook to allow features to block targeting.
type TargetCtx struct {
	Source types.ActorIdentity // Who is targeting
	Target types.ActorIdentity // Who is being targeted

	// Control flags
	Cancel       bool
	CancelReason string
}

// ActivationSpec describes an activatable ability for UI/AI discovery
type ActivationSpec struct {
	Key           types.FeatureInstanceID
	Name          string
	Cost          types.ActionCost
	Target        targeting.TargetSpec
	Description   string
	Tags          types.Tags
	PendingChoice bool
}

// ActivationActor is the actor activating a feature.
type ActivationActor interface {
	types.Classer
	HasEffect(types.EffectType) bool
	EquippedArmor() items.Armor
}

// Activator is an ActivationActor on its turn, with the budget an
// ActivationCtx's Turn is built from.
type Activator interface {
	ActivationActor
	TurnActor
	TurnBudget() types.TurnBudget
}

// ActivationCtx provides context for ability activation (read-only)
type ActivationCtx struct {
	Actor    ActivationActor
	Turn     *TurnCtx
	Action   *ActionCtx
	RNG      RNG
	Prompter types.Prompter
	Params   map[string]any
}

type UseCtx struct {
	Actor types.Classer
}

// ActivationResult contains the intents produced by an activation
// The engine applies these intents centrally, preserving mutation boundaries
type ActivationResult struct {
	// Effect intents to apply
	ApplyEffects []intent.IntentEffect

	FeatureGrantIntent []intent.IntentFeatureGrant

	HealIntent []intent.IntentHeal

	LevelUpIntents []intent.IntentLevelUp

	// Log messages for event system
	Log []string

	// Cost for even the reduceTurnBudgetSpent
	Cost types.ActionCost

	// Dispel after activation
	Dispel bool

	// Control flags
	Cancel       bool
	CancelReason string
}

// ReactionActor is the actor whose action opened a reaction window, with what
// the triggers need to know about it.
type ReactionActor interface {
	types.ActorIdentity
	HasEffect(types.EffectType) bool
}

// ReactionCaster supplies the prepared spells and resources used to offer reactions.
type ReactionCaster interface {
	PreparedSpells() []types.SpellKey
	PreparedSpellEntries() []types.PreparedSpellEntry
	SpellSlotsRemaining() [10]int
}

// ReactionCtx is one reactor's view of the event that may open a reaction
// window. Build it with NewReactionCtx; rules.Triggered decides whether a
// reaction's trigger matches it. For an attack, OperationID and Roll are the
// attack's. SpellKey, ClassKey and SlotLevel carry the selected reaction spell.
// Controllers and resolvers supply Reactor before discovering choices.
type ReactionCtx struct {
	Reactor          ReactionCaster
	SpellKey         types.SpellKey
	Event            events.Event
	ReactorActorID   types.ActorID
	InitiatorActorID types.ActorID
	Initiator        ReactionActor
	ReactorPos       types.Pos
	InitiatorPos     types.Pos
	InitiatorFromPos types.Pos
	OperationID      types.OperationID
	Roll             types.RollOutcome
	ClassKey         types.ClassKey
	SlotLevel        int
}

// ReactionSpec declares a reaction: what triggers it and what it costs beyond
// the reaction itself. Spell names the spell a reaction casts, so its slot can
// be checked before it is offered; the cast resolver spends it.
type ReactionSpec struct {
	Trigger           types.ReactionTrigger
	FeatureInstanceID types.FeatureInstanceID
	Name              string
	Description       string
	Spell             types.SpellKey
	Tags              types.Tags
}

type ArmorClassCtx struct {
	HasArmor  bool
	HasShield bool
	Stats     types.Stats
	Base      int
	AC        int
	Bonus     int
}

// ReactionResult is what a reaction does. Next is the work it schedules, such
// as an Opportunity Attack's attack; the reaction has already paid for it.
type ReactionResult struct {
	Next []intent.Intent

	// Control flags
	Cancel       bool
	CancelReason string
}

type ConcentrationCheckCtx struct {
	ActualDamage   int
	Roll           *roll.Context
	Actor          types.ActorStats
	Failed         bool
	CastInstanceID types.CastInstanceID
}
