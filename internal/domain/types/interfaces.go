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

// Defender represents an actor defending in combat.
// Used by: AttackCtx, DamageCtx for receiving attacks/damage.
type Combatant interface {
	ActorIdentity            // Composes base ID() method
	AC() int                 // Check if defender is dead
	IsDead() bool            // Check if defender is dead
	TakeDamage(int) int      // Apply damage, returns actual damage taken
	ClassLevel(ClassKey) int // Get level in specific class
	Stats() Stats            // Get level in specific class
	Modifier(int) int        // Get level in specific class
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
