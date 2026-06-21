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

type Classer interface {
	ActorIdentity            // Composes base ID() method
	ClassLevel(ClassKey) int // Get level in specific class
	GetResource(ResourceKey) *Resource
}

type Rester interface {
	Classer
	GrantHeroicInspiration()
}

// Defender represents an actor defending in combat.
// Used by: AttackCtx, DamageCtx for receiving attacks/damage.
type Combatant interface {
	ActorIdentity // Composes base ID() method
	ActorStats
	IsDead() bool            // Check if defender is dead
	ClassLevel(ClassKey) int // Get level in specific class
	TurnBudget() TurnBudget
}

// AttackerProgressor represents an attacker with class progression.
// Used by: DamageCtx for features that scale damage by class level (FavoredFoe, SneakAttack).
//
// This interface composes Attacker and Progressor to provide both
// combat capabilities and class progression tracking.
type AttackerProgressor interface {
	Combatant  // ID(), Stats()
	Progressor // ClassLevel(ClassKey)
}

type ActorStats interface {
	ActorIdentity
	Stats() Stats
	Effects() []*Effect
	ProficiencyBonus() int
	Proficiencies() Tags
}
