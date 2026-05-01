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
	HalfDamage bool // Only take half damage on save
	HalfMove   bool // Only pushed half distance on save
}

// Stats holds core ability scores (D&D standard 3-20, typically 8-18)
type Stats struct {
	Str     int // Strength
	StrProf bool
	Dex     int // Dexterity
	DexProf bool
	Con     int // Constitution
	ConProf bool
	Int     int // Intelligence
	IntProf bool
	Wis     int // Wisdom
	WisProf bool
	Cha     int // Charisma
	ChaProf bool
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

func (s Stats) IsProficient(stat Stat) bool {
	switch stat {
	case Strength:
		return s.StrProf
	case Dexterity:
		return s.DexProf
	case Constitution:
		return s.ConProf
	case Intelligence:
		return s.IntProf
	case Wisdom:
		return s.WisProf
	case Charisma:
		return s.ChaProf
	default:
		return false
	}

}
