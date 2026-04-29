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
