package types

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

type SavingThrow struct {
	Stat       Stat
	Difficulty int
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

// Get retrieves an ability score by stat type (for saving throws, spell DCs, etc.)
func (s Stats) Modifier(stat Stat) int {
	switch stat {
	case Strength:
		return (s.Str - 10) / 2
	case Dexterity:
		return (s.Dex - 10) / 2
	case Constitution:
		return (s.Con - 10) / 2
	case Intelligence:
		return (s.Int - 10) / 2
	case Wisdom:
		return (s.Wis - 10) / 2
	case Charisma:
		return (s.Cha - 10) / 2
	default:
		return 0 // Default to 10 (no modifier)
	}
}
