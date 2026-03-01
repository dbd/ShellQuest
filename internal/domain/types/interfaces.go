package types

type ActorIdentity interface {
	ID() ActorID
}

// Progressor represents an actor with class progression.
// Used by: Features that scale by class level (FavoredFoe, SneakAttack).
type Progressor interface {
	ActorIdentity            // Composes base ID() method
	ClassLevel(ClassKey) int // Get level in specific class
}

// Attacker represents an actor attacking in combat.
// Used by: AttackCtx for executing attack rolls.
type Attacker interface {
	ActorIdentity // Composes base ID() method
	Stats() Stats // Get ability scores for attack/damage modifiers
}

// Defender represents an actor defending in combat.
// Used by: AttackCtx, DamageCtx for receiving attacks/damage.
type Defender interface {
	ActorIdentity       // Composes base ID() method
	IsDead() bool       // Check if defender is dead
	TakeDamage(int) int // Apply damage, returns actual damage taken
}

// AttackerProgressor represents an attacker with class progression.
// Used by: DamageCtx for features that scale damage by class level (FavoredFoe, SneakAttack).
//
// This interface composes Attacker and Progressor to provide both
// combat capabilities and class progression tracking.
type AttackerProgressor interface {
	Attacker   // ID(), Stats()
	Progressor // ClassLevel(ClassKey)
}
