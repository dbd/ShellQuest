package intent

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Intent is an instruction to the domain. It may come from a controller, a
// resolver's follow-ups or game's turn sequencing. Origin says which, so game
// can refuse an intent sent from the wrong place, and WithActor returns a copy
// acting as id, so game can pin a controller's intent to its own actor.
// Intents are plain values with no pointers, so they can cross the
// controller-client boundary.
type Intent interface {
	Name() string
	Origin() Origin
	WithActor(id types.ActorID) Intent
}

// Origin is where an intent may come from.
type Origin int

const (
	OriginController Origin = iota + 1 // a controller's action: attack, cast, move, …
	OriginReaction                     // a controller's answer in a reaction window
	OriginGame                         // game's sequencing: IntentStartTurn
	OriginInternal                     // follow-ups: spell attacks, attack rolls
)

// IntentEffect represents a request to apply an effect to an actor
type IntentEffect struct {
	TargetActorID types.ActorID
	EffectType    types.EffectType
	Duration      types.Duration
	Source        types.FeatureInstanceID // types.FeatureInstanceID as uint64
	ClassKey      types.ClassKey
	Params        map[string]any
}

func (IntentEffect) Name() string   { return "IntentEffect" }
func (IntentEffect) Origin() Origin { return OriginInternal }
func (i IntentEffect) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

type IntentFeatureGrant struct {
	TargetActorID types.ActorID

	TypeKey types.EffectType

	Params map[string]any
	Unique bool
	Source string
}

func (IntentFeatureGrant) Name() string   { return "IntentFeatureGrant" }
func (IntentFeatureGrant) Origin() Origin { return OriginInternal }
func (i IntentFeatureGrant) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

type IntentLevelUp struct {
	ActorID  types.ActorID
	ClassKey types.ClassKey
}

func (IntentLevelUp) Name() string   { return "IntentLevelUp" }
func (IntentLevelUp) Origin() Origin { return OriginInternal }
func (i IntentLevelUp) WithActor(id types.ActorID) Intent {
	i.ActorID = id
	return i
}

// IntentAttack is a weapon attack. Cost is what the attacker pays for it; the
// resolver checks and spends it. A player's controller builds it from the
// option chosen; the AI and reactions build it directly. An attack with no
// cost has been paid for by whatever scheduled it, such as a reaction.
type IntentAttack struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	Cost       types.ActionCost
}

func (IntentAttack) Name() string   { return "IntentAttack" }
func (IntentAttack) Origin() Origin { return OriginController }
func (i IntentAttack) WithActor(id types.ActorID) Intent {
	i.AttackerID = id
	return i
}

// IntentSpellAttack is one spell attack roll against one target: a beam or a
// ray. The cast that schedules it has already paid.
type IntentSpellAttack struct {
	CasterID  types.ActorID
	TargetID  types.ActorID
	SpellKey  types.SpellKey
	ClassKey  types.ClassKey
	Cost      types.ActionCost
	SlotLevel int
}

func (IntentSpellAttack) Name() string   { return "IntentSpellAttack" }
func (IntentSpellAttack) Origin() Origin { return OriginInternal }
func (i IntentSpellAttack) WithActor(id types.ActorID) Intent {
	i.CasterID = id
	return i
}

// DamageSpec describes an attack's damage on a hit, before it is rolled.
type DamageSpec struct {
	Base int
	Dice dice.Dice
	Type types.DamageType
	Tags types.Tags
}

// IntentAttackRoll decides an attack that has been rolled: it compares Roll
// against the defender's AC at the time it runs and, on a hit, rolls Damage.
type IntentAttackRoll struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	Roll       types.RollOutcome
	Damage     DamageSpec
}

func (IntentAttackRoll) Name() string   { return "IntentAttackRoll" }
func (IntentAttackRoll) Origin() Origin { return OriginInternal }
func (i IntentAttackRoll) WithActor(id types.ActorID) Intent {
	i.AttackerID = id
	return i
}

// IntentActivate activates a feature. A player's controller builds it from
// the option chosen; the AI builds it directly.
type IntentActivate struct {
	TargetActorID     types.ActorID
	FeatureInstanceID types.FeatureInstanceID
}

func (IntentActivate) Name() string   { return "IntentActivate" }
func (IntentActivate) Origin() Origin { return OriginController }
func (i IntentActivate) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

type IntentEquip struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentEquip) Name() string   { return "IntentEquip" }
func (IntentEquip) Origin() Origin { return OriginController }
func (i IntentEquip) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

type IntentUnequip struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentUnequip) Name() string   { return "IntentUnequip" }
func (IntentUnequip) Origin() Origin { return OriginController }
func (i IntentUnequip) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

type IntentDisposeItem struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentDisposeItem) Name() string   { return "IntentDisposeItem" }
func (IntentDisposeItem) Origin() Origin { return OriginController }
func (i IntentDisposeItem) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

type IntentGrantItem struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentGrantItem) Name() string   { return "IntentGrantItem" }
func (IntentGrantItem) Origin() Origin { return OriginInternal }
func (i IntentGrantItem) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

type IntentMove struct {
	TargetActorID types.ActorID
	TargetPos     types.Pos
}

func (IntentMove) Name() string   { return "IntentMove" }
func (IntentMove) Origin() Origin { return OriginController }
func (i IntentMove) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

// IntentReact uses FeatureInstanceID as ReactorActorID's reaction to Event.
// The server pins ReactorActorID and Event, so a controller can't claim
// another actor or event. SpellKey, ClassKey and SlotLevel identify the selected
// reaction spell; FeatureInstanceID alone does not identify a spell choice.
type IntentReact struct {
	SpellKey          types.SpellKey
	ReactorActorID    types.ActorID
	FeatureInstanceID types.FeatureInstanceID
	Event             events.Event
	ClassKey          types.ClassKey
	SlotLevel         int
}

func (IntentReact) Name() string   { return "IntentReact" }
func (IntentReact) Origin() Origin { return OriginReaction }
func (i IntentReact) WithActor(id types.ActorID) Intent {
	i.ReactorActorID = id
	return i
}

type IntentEndTurn struct {
	TargetActorID types.ActorID
	TurnNumber    int
}

func (IntentEndTurn) Name() string   { return "IntentEndTurn" }
func (IntentEndTurn) Origin() Origin { return OriginController }
func (i IntentEndTurn) WithActor(id types.ActorID) Intent {
	i.TargetActorID = id
	return i
}

// IntentStartTurn starts an actor's turn. game's sequencer sends it when the
// turn order advances; a controller never does.
type IntentStartTurn struct {
	ActorID    types.ActorID
	TurnNumber int
}

func (IntentStartTurn) Name() string   { return "IntentStartTurn" }
func (IntentStartTurn) Origin() Origin { return OriginGame }
func (i IntentStartTurn) WithActor(id types.ActorID) Intent {
	i.ActorID = id
	return i
}

// IntentPromptResponse answers a prompt. It is read from the prompt's own
// channel and never routed.
type IntentPromptResponse struct {
	Prompt types.PromptCtx
}

func (IntentPromptResponse) Name() string                     { return "IntentPromptResponse" }
func (IntentPromptResponse) Origin() Origin                   { return OriginController }
func (i IntentPromptResponse) WithActor(types.ActorID) Intent { return i }

// IntentCast casts a spell. Cost must match the spell's casting time. A
// player's controller builds it from the option chosen; reactions build it
// directly. A cast with no cost has been paid for by whatever scheduled it,
// such as a reaction.
type IntentCast struct {
	CasterID  types.ActorID
	TargetIDs []types.ActorID
	Pos       types.Pos
	SpellKey  types.SpellKey
	ClassKey  types.ClassKey
	SlotLevel int
	Cost      types.ActionCost
}

func (IntentCast) Name() string   { return "IntentCast" }
func (IntentCast) Origin() Origin { return OriginController }
func (i IntentCast) WithActor(id types.ActorID) Intent {
	i.CasterID = id
	return i
}

type IntentHeal struct {
	TargetID types.ActorID
	Dice     dice.Dice
	Base     int
}

func (IntentHeal) Name() string   { return "IntentHeal" }
func (IntentHeal) Origin() Origin { return OriginInternal }
func (i IntentHeal) WithActor(id types.ActorID) Intent {
	i.TargetID = id
	return i
}
