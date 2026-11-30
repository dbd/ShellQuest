package types

// Type categorizes the type of roll being made
type RollType int

const (
	RollTypeAbilityCheck RollType = iota
	RollTypeAttack
	RollTypeSpellAttack
	RollTypeSavingThrow
	RollTypeSkillCheck
	RollTypeInitiative
	RollTypeConcentrationCheck
)

func (t RollType) String() string {
	switch t {
	case RollTypeAbilityCheck:
		return "Ability Check"
	case RollTypeAttack:
		return "Attack"
	case RollTypeSpellAttack:
		return "Attack"
	case RollTypeSavingThrow:
		return "Saving Throw"
	case RollTypeSkillCheck:
		return "Skill Check"
	case RollTypeInitiative:
		return "Initiative"
	case RollTypeConcentrationCheck:
		return "Concentration Check"
	default:
		return "Unknown"
	}
}

// RollOutcome is the data of a roll: its inputs and, once rolled, its result.
// It has no methods that mutate or reroll, so it is safe to carry on events
// and intents.
type RollOutcome struct {
	RollerID ActorID
	Type     RollType
	Tags     Tags
	DC       int

	StatModifier int
	FlatBonus    int
	Advantage    bool
	Disadvantage bool

	RawRoll         int
	Rerolled        bool
	RerolledTrigger string
	BonusDice       []int
	BonusRolled     int
	Total           int
	Rolled          int

	Natural1  bool
	Natural20 bool
	Success   bool
}
