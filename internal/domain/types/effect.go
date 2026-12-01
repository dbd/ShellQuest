package types

type EffectType string

const (
	EffectBlinded       EffectType = "Blinded"
	EffectCharmed       EffectType = "Charmed"
	EffectDeafened      EffectType = "Deafened"
	EffectExhaustion    EffectType = "Exhausted"
	EffectFrightened    EffectType = "Frightened"
	EffectGrappled      EffectType = "Grappeled"
	EffectIncapacitated EffectType = "Incapacitated"
	EffectInvisible     EffectType = "Invisible"
	EffectParalyzed     EffectType = "Paralyzed"
	EffectPetrified     EffectType = "Petrified"
	EffectPoisoned      EffectType = "Poisoned"
	EffectProne         EffectType = "Prone"
	EffectRestrained    EffectType = "Restrained"
	EffectStunned       EffectType = "Stunned"
	EffectUnconscious   EffectType = "Unconscious"
	EffectConcentrating EffectType = "Concentrating"

	// Features
	EffectRaging            EffectType = "Raging"
	EffectDisengaged        EffectType = "Disengaged"
	EffectRecklessAttacking EffectType = "RecklessAttacking"
	EffectActionSurging     EffectType = "ActionSurging"

	// Spells
	EffectHideousLaughter EffectType = "HideousLaughter"
	EffectShielded        EffectType = "Shielded"

	// Proficiency
	EffectGrantedProficiency  EffectType = "GrantedProficiency"
	EffectGrantedStatModifier EffectType = "GrantedStatModifier"
)

type Effect struct {
	Type               EffectType
	FeatureSourceID    FeatureInstanceID
	FeatureInstanceID  FeatureInstanceID
	CastInstanceID     CastInstanceID
	SpellKey           SpellKey // Used only for concentration to lookup the name
	ActorSourceID      ActorID
	Duration           Duration
	Ticks              Tick
	GrantedProficiency Tags
	StatMods           Stats
}

func (e *Effect) Tick() bool {
	if e.Duration == DurationIndefinite {
		return false // Never expires naturally
	}

	e.Ticks--
	return e.Ticks <= 0
}
