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
