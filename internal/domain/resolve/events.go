package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// EventRaw represents a generic structured trace event
// Use this for ad-hoc logging or where typed events don't exist yet
type ReactedEvent struct {
	trace.EventRaw
	Initiator types.ActorID
	Reactor   types.ActorID
	Trigger   types.ReactionTrigger
}

// Implement Event interface for EventRaw
func (e *ReactedEvent) Scope() string      { return "" }
func (e *ReactedEvent) Level() trace.Level { return trace.Info }
func (e *ReactedEvent) Kind() string       { return "Reacted Event" }
func (e *ReactedEvent) String() string {
	return fmt.Sprintf("%d reacted to %d %s", e.Reactor, e.Initiator, e.Trigger)
}
func (e *ReactedEvent) SpanID() uint64             { return e.SpanId }
func (e *ReactedEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *ReactedEvent) Type() trace.EventType      { return e.EventType }
func (e *ReactedEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *ReactedEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *ReactedEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *ReactedEvent) SendToBridge() bool         { return true }

func NewReactedEvent(initiator, reactor types.ActorID, trigger types.ReactionTrigger) *ReactedEvent {
	return &ReactedEvent{
		EventRaw: trace.EventRaw{
			Fields: map[string]any{
				"initiator": initiator,
				"reactor":   reactor,
				"trigger":   trigger,
			},
		},
		Initiator: initiator,
		Reactor:   reactor,
		Trigger:   trigger,
	}
}

type AttackEvent struct {
	trace.EventRaw
	Attacker types.ActorID
	Defender types.ActorID
}

// Implement Event interface for EventRaw
func (e *AttackEvent) Scope() string      { return "" }
func (e *AttackEvent) Level() trace.Level { return trace.Info }
func (e *AttackEvent) Kind() string       { return "Attack Event" }
func (e *AttackEvent) String() string {
	return fmt.Sprintf("%d attacked %d ", e.Attacker, e.Defender)
}
func (e *AttackEvent) SpanID() uint64             { return e.SpanId }
func (e *AttackEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *AttackEvent) Type() trace.EventType      { return e.EventType }
func (e *AttackEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *AttackEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *AttackEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *AttackEvent) SendToBridge() bool         { return true }

func NewAttackEvent(attacker, defender types.ActorID) *AttackEvent {
	return &AttackEvent{
		EventRaw: trace.EventRaw{
			Fields: map[string]any{
				"attacker": attacker,
				"defender": defender,
			},
		},
		Attacker: attacker,
		Defender: defender,
	}
}

type AttackRollEvent struct {
	trace.EventRaw
	Attacker      types.ActorID
	Defender      types.ActorID
	RawRoll       int
	Bonus         int
	DC            int
	Success       bool
	Rerolled      bool
	RerollTrigger string
}

// Implement Event interface for EventRaw
func (e *AttackRollEvent) Scope() string      { return "" }
func (e *AttackRollEvent) Level() trace.Level { return trace.Info }
func (e *AttackRollEvent) Kind() string       { return "Attack Event" }
func (e *AttackRollEvent) String() string {
	s := "Failed"
	if e.Success {
		s = "Success"
	}
	return fmt.Sprintf("%s!: %d + %d vs %d ", s, e.RawRoll, e.Bonus, e.DC)
}
func (e *AttackRollEvent) SpanID() uint64             { return e.SpanId }
func (e *AttackRollEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *AttackRollEvent) Type() trace.EventType      { return e.EventType }
func (e *AttackRollEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *AttackRollEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *AttackRollEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *AttackRollEvent) SendToBridge() bool         { return true }

func NewAttackRollEvent(attacker, defender types.ActorID, rr, b, dc int, success bool, rrd bool, rt string) *AttackRollEvent {
	return &AttackRollEvent{
		EventRaw: trace.EventRaw{
			Fields: map[string]any{
				"attacker":      attacker,
				"defender":      defender,
				"rawRoll":       rr,
				"bonus":         b,
				"dc":            dc,
				"success":       success,
				"rerolled":      rrd,
				"rerolltrigger": rt,
			},
		},
		Attacker:      attacker,
		Defender:      defender,
		RawRoll:       rr,
		Bonus:         b,
		DC:            dc,
		Success:       success,
		Rerolled:      rrd,
		RerollTrigger: rt,
	}
}

type DamageEvent struct {
	trace.EventRaw
	Target types.ActorID
	Rolled []int
	Dice   dice.Dice
	Base   int
	Damage int
	Taken  int
}

// Implement Event interface for EventRaw
func (e *DamageEvent) Scope() string      { return "" }
func (e *DamageEvent) Level() trace.Level { return trace.Info }
func (e *DamageEvent) Kind() string       { return "Damage Event" }
func (e *DamageEvent) String() string {
	return fmt.Sprintf("%d: took damage %d + %d -> %d ", e.Target, e.Rolled, e.Base, e.Taken)
}
func (e *DamageEvent) SpanID() uint64             { return e.SpanId }
func (e *DamageEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *DamageEvent) Type() trace.EventType      { return e.EventType }
func (e *DamageEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *DamageEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *DamageEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *DamageEvent) SendToBridge() bool         { return true }

func NewDamageEvent(target types.ActorID, rolls []int, dice dice.Dice, base, dmg, taken int) *DamageEvent {
	return &DamageEvent{
		EventRaw: trace.EventRaw{
			Fields: map[string]any{
				"target": target,
				"damage": dmg,
				"taken":  taken,
				"rolls":  rolls,
				"dice":   dice,
				"base":   base,
			},
		},
		Target: target,
		Damage: dmg,
		Taken:  taken,
		Rolled: rolls,
		Dice:   dice,
		Base:   base,
	}
}

type CastEvent struct {
	trace.EventRaw
	Caster   types.ActorID
	Targets  []types.ActorID
	Pos      types.Pos
	SpellKey types.SpellKey
}

// Implement Event interface for EventRaw
func (e *CastEvent) Scope() string      { return "" }
func (e *CastEvent) Level() trace.Level { return trace.Info }
func (e *CastEvent) Kind() string       { return "Cast Event" }
func (e *CastEvent) String() string {
	return fmt.Sprintf("%d cast %s ", e.Caster, e.SpellKey)
}
func (e *CastEvent) SpanID() uint64             { return e.SpanId }
func (e *CastEvent) ParentSpanID() uint64       { return e.ParentSpanId }
func (e *CastEvent) Type() trace.EventType      { return e.EventType }
func (e *CastEvent) SetSpanID(id uint64)        { e.SpanId = id }
func (e *CastEvent) SetParentSpanID(id uint64)  { e.ParentSpanId = id }
func (e *CastEvent) SetType(et trace.EventType) { e.EventType = et }
func (e *CastEvent) SendToBridge() bool         { return true }

func NewCastEvent(caster types.ActorID, key types.SpellKey) *CastEvent {
	return &CastEvent{
		EventRaw: trace.EventRaw{
			Fields: map[string]any{
				"caster": caster,
				"spell":  key,
			},
		},
		Caster:   caster,
		SpellKey: key,
	}
}
