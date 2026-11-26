package intent

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Intent is an instruction to the domain. It may come from a controller, a
// resolver's follow-ups or game's turn sequencing; which intents a controller
// may send is decided at the controller boundary.
type Intent interface {
	Name() string
}

// EffectIntent represents a request to apply an effect to an actor
type IntentEffect struct {
	TargetActorID types.ActorID
	EffectType    types.EffectType
	Duration      types.Duration
	Source        types.FeatureInstanceID // types.FeatureInstanceID as uint64
	ClassKey      types.ClassKey
	Params        map[string]any
}

func (IntentEffect) Name() string { return "IntentEffect" }

// DamageIntent represents a request to deal direct damage
type IntentDamage struct {
	AttackerID types.ActorID
	DefenderID types.ActorID
	BaseDamage int
	DamageType types.DamageType
	Tags       types.Tags
}

func (IntentDamage) Name() string { return "IntentDamage" }

// CapabilitiesIntent represents a request request to update capabilties
type IntentCapabilities struct {
	TargetActorID types.ActorID
	Tags          types.Tags
}

func (IntentCapabilities) Name() string { return "IntentCapabilities" }

type IntentFeatureGrant struct {
	TargetActorID types.ActorID

	TypeKey types.EffectType

	Params map[string]any
	Unique bool
	Source string
}

func (IntentFeatureGrant) Name() string { return "IntentFeatureGrant" }

type IntentLevelUp struct {
	ActorID  types.ActorID
	ClassKey types.ClassKey
}

func (IntentLevelUp) Name() string { return "IntentLevelUp" }

// EffectIntent represents a request to apply an effect to an actor
type IntentAttack struct {
	AttackerID   types.ActorID
	DefenderID   types.ActorID
	BaseDamage   int
	DamageType   types.DamageType
	Cost         types.ActionCost
	Disadvantage bool
	Params       map[string]any
}

func (IntentAttack) Name() string { return "IntentAttack" }

type IntentActivate struct {
	TargetActorID     types.ActorID
	FeatureInstanceID types.FeatureInstanceID
}

func (IntentActivate) Name() string { return "IntentActivate" }

type IntentEquip struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentEquip) Name() string { return "IntentEquip" }

type IntentUnequip struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentUnequip) Name() string { return "IntentUnequip" }

type IntentDisposeItem struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentDisposeItem) Name() string { return "IntentDisposeItem" }

type IntentGrantItem struct {
	TargetActorID  types.ActorID
	ItemInstanceID types.ItemInstanceID
}

func (IntentGrantItem) Name() string { return "IntentGrantItem" }

type IntentMove struct {
	TargetActorID types.ActorID
	TargetPos     types.Pos
}

func (IntentMove) Name() string { return "IntentMove" }

// IntentReact uses FeatureInstanceID as ReactorActorID's reaction to Event.
// The server pins ReactorActorID and Event, so a controller can't claim
// another actor or event.
type IntentReact struct {
	ReactorActorID    types.ActorID
	FeatureInstanceID types.FeatureInstanceID
	Event             events.Event
}

func (IntentReact) Name() string { return "IntentReact" }

type IntentEndTurn struct {
	TargetActorID types.ActorID
}

func (IntentEndTurn) Name() string { return "IntentEndTurn" }

// IntentStartTurn starts an actor's turn. game's sequencer sends it when the
// turn order advances; a controller never does.
type IntentStartTurn struct {
	ActorID    types.ActorID
	TurnNumber int
}

func (IntentStartTurn) Name() string { return "IntentStartTurn" }

type IntentPromptResponse struct {
	Prompt types.PromptCtx
}

func (IntentPromptResponse) Name() string { return "IntentPromptResponse" }

type IntentCast struct {
	CasterID  types.ActorID
	TargetIDs []types.ActorID
	Pos       types.Pos
	SpellKey  types.SpellKey
	ClassKey  types.ClassKey
	SlotLevel int
	Cost      types.ActionCost
}

func (IntentCast) Name() string { return "IntentCast" }

type IntentHeal struct {
	TargetID types.ActorID
	Dice     dice.Dice
	Base     int
}

func (IntentHeal) Name() string { return "IntentHeal" }
