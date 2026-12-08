package types

import "fmt"

// ReactionTrigger names what a reaction answers, as specific as the SRD's
// trigger text. rules.Triggered decides whether an event matches it for a
// given reactor.
type ReactionTrigger string

const (
	// TriggerLeavesReach: a creature you can see leaves your reach
	// (Opportunity Attack).
	TriggerLeavesReach ReactionTrigger = "leaves_reach"
	// TriggerHitByAttack: you are hit by an attack roll (Shield).
	TriggerHitByAttack ReactionTrigger = "hit_by_attack"
	// TriggerTookDamage: you take damage from a creature (Hellish Rebuke).
	TriggerTookDamage ReactionTrigger = "took_damage"
)

// ActionOption is one feature an actor could use, as shown to whoever is
// choosing: an activatable on their turn, or a reaction in a window.
// Unavailable is empty when the option can be chosen; otherwise it is the
// player-facing reason it can't. A reaction spell names its Spell and the
// Classes that have it prepared, so the chooser knows to pick a slot and a
// class.
type ActionOption struct {
	ID          FeatureInstanceID
	Action      ActionType
	Cost        ActionCost
	Classes     []ClassKey
	Description string
	Name        string
	Spell       SpellKey
	Unavailable string
}

// Available reports whether the option can be chosen.
func (o ActionOption) Available() bool { return o.Unavailable == "" }

// ReactionTriggerFromString returns the declared reaction trigger named s
func ReactionTriggerFromString(s string) (ReactionTrigger, error) {
	switch value := ReactionTrigger(s); value {
	case TriggerLeavesReach,
		TriggerHitByAttack,
		TriggerTookDamage:
		return value, nil
	default:
		return "", fmt.Errorf("unknown reaction trigger %q", s)
	}
}
