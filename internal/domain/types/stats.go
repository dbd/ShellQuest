package types

import "fmt"

// Stat identifies which ability score (for saving throws, spell DCs, etc.)
type Stat int

const (
	Strength Stat = iota
	Dexterity
	Constitution
	Intelligence
	Wisdom
	Charisma
)

func (s Stat) String() string {
	switch s {
	case Strength:
		return "Strength"
	case Dexterity:
		return "Dexterity"
	case Constitution:
		return "Constitution"
	case Intelligence:
		return "Intelligence"
	case Wisdom:
		return "Wisdom"
	case Charisma:
		return "Charisma"
	default:
		return "Unknown"
	}
}

func (s Stat) SavingThrow() SavingThrowProficiency {
	switch s {
	case Strength:
		return SavingThrowStrength
	case Dexterity:
		return SavingThrowDexterity
	case Constitution:
		return SavingThrowConstitution
	case Intelligence:
		return SavingThrowIntelligence
	case Wisdom:
		return SavingThrowWisdom
	case Charisma:
		return SavingThrowCharisma
	default:
		return "Unknown"
	}
}

// Abbreviation returns the 3-letter abbreviation
func (s Stat) Abbr() string {
	switch s {
	case Strength:
		return "STR"
	case Dexterity:
		return "DEX"
	case Constitution:
		return "CON"
	case Intelligence:
		return "INT"
	case Wisdom:
		return "WIS"
	case Charisma:
		return "CHA"
	default:
		return "???"
	}
}

// ToString returns the stable name used in content and saves
func (s Stat) ToString() string {
	switch s {
	case Strength:
		return "strength"
	case Dexterity:
		return "dexterity"
	case Constitution:
		return "constitution"
	case Intelligence:
		return "intelligence"
	case Wisdom:
		return "wisdom"
	case Charisma:
		return "charisma"
	default:
		return "unknown"
	}
}

func StatFromString(s string) (Stat, error) {
	switch s {
	case "strength":
		return Strength, nil
	case "dexterity":
		return Dexterity, nil
	case "constitution":
		return Constitution, nil
	case "intelligence":
		return Intelligence, nil
	case "wisdom":
		return Wisdom, nil
	case "charisma":
		return Charisma, nil
	default:
		return 0, fmt.Errorf("unknown stat %q", s)
	}
}

func (s Stat) MarshalText() ([]byte, error) {
	return []byte(s.ToString()), nil
}

func (s *Stat) UnmarshalText(text []byte) error {
	stat, err := StatFromString(string(text))
	if err != nil {
		return err
	}
	*s = stat
	return nil
}

type SavingThrow struct {
	Stat       Stat
	Difficulty int
	HalfDamage bool       // Only take half damage on save
	HalfMove   bool       // Only pushed half distance on save
	Against    EffectType // Condition being resisted; zero if save is not against a condition
}

type SavingThrowProficiency string

const (
	SavingThrowStrength     SavingThrowProficiency = "tag.saving_throw.strength"
	SavingThrowDexterity    SavingThrowProficiency = "tag.saving_throw.dexterity"
	SavingThrowConstitution SavingThrowProficiency = "tag.saving_throw.constitution"
	SavingThrowIntelligence SavingThrowProficiency = "tag.saving_throw.intelligence"
	SavingThrowWisdom       SavingThrowProficiency = "tag.saving_throw.wisdom"
	SavingThrowCharisma     SavingThrowProficiency = "tag.saving_throw.charisma"
)

func (s SavingThrowProficiency) String() string {
	return string(s)
}

// Stats holds core ability scores (D&D standard 3-20, typically 8-18)
type Stats struct {
	Str int // Strength
	Dex int // Dexterity
	Con int // Constitution
	Int int // Intelligence
	Wis int // Wisdom
	Cha int // Charisma
}

func DefaultStats() Stats {
	return Stats{
		Str: 10,
		Dex: 10,
		Con: 10,
		Int: 10,
		Wis: 10,
		Cha: 10,
	}
}

// Get retrieves an ability score by stat type (for saving throws, spell DCs, etc.)
func (s Stats) Get(stat Stat) int {
	switch stat {
	case Strength:
		return s.Str
	case Dexterity:
		return s.Dex
	case Constitution:
		return s.Con
	case Intelligence:
		return s.Int
	case Wisdom:
		return s.Wis
	case Charisma:
		return s.Cha
	default:
		return 10 // Default to 10 (no modifier)
	}
}

// SkillModifier returns the ability modifier for the governing stat of the given skill.
func (s Stats) SkillModifier(skill Skill) int {
	return s.Modifier(skill.Stat())
}

// Modifier returns the D&D ability modifier for the given stat: (score-10)/2.
func (s Stats) Modifier(stat Stat) int {
	switch stat {
	case Strength:
		if s.Str < 10 {
			s.Str -= 1
		}
		return (s.Str - 10) / 2
	case Dexterity:
		if s.Dex < 10 {
			s.Dex -= 1
		}
		return (s.Dex - 10) / 2
	case Constitution:
		if s.Con < 10 {
			s.Con -= 1
		}
		return (s.Con - 10) / 2
	case Intelligence:
		if s.Int < 10 {
			s.Int -= 1
		}
		return (s.Int - 10) / 2
	case Wisdom:
		if s.Wis < 10 {
			s.Wis -= 1
		}
		return (s.Wis - 10) / 2
	case Charisma:
		if s.Cha < 10 {
			s.Cha -= 1
		}
		return (s.Cha - 10) / 2
	default:
		return 0 // Default to 10 (no modifier)
	}
}
