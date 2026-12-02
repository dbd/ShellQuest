package dice

import "fmt"

// Die represents a die type by its number of sides
type Die int

// Dice represents a slice of Die
type Dice []Die

const (
	D4   Die = 4
	D6   Die = 6
	D8   Die = 8
	D10  Die = 10
	D12  Die = 12
	D20  Die = 20
	D100 Die = 100
)

// RNG interface for rolling dice (avoids import cycle)
type RNG interface {
	Roll(sides int) int
}

// Roll rolls this die once using the provided RNG
func (d Die) Roll(rng RNG) int {
	return rng.Roll(int(d))
}

// RollN rolls this die n times and returns the sum
func (d Die) RollN(rng RNG, n int) int {
	sum := 0
	for range n {
		sum += d.Roll(rng)
	}
	return sum
}

// RepeatDie takes a die a repeats N times in a Dice slice of Die
// used when scaling damage die with a feature or attack
func RepeatDie(d Die, n int) Dice {
	out := make([]Die, n)
	for i := range out {
		out[i] = d
	}
	return out
}

func (d Dice) Roll(rng RNG) int {
	sum := 0
	for _, die := range d {
		sum += die.Roll(rng)
	}
	return sum
}

// ToString returns the stable name used in content and saves
func (d Die) ToString() string {
	switch d {
	case D4:
		return "d4"
	case D6:
		return "d6"
	case D8:
		return "d8"
	case D10:
		return "d10"
	case D12:
		return "d12"
	case D20:
		return "d20"
	case D100:
		return "d100"
	default:
		return "unknown"
	}
}

func DieFromString(s string) (Die, error) {
	switch s {
	case "d4":
		return D4, nil
	case "d6":
		return D6, nil
	case "d8":
		return D8, nil
	case "d10":
		return D10, nil
	case "d12":
		return D12, nil
	case "d20":
		return D20, nil
	case "d100":
		return D100, nil
	default:
		return 0, fmt.Errorf("unknown die %q", s)
	}
}

func (d Die) MarshalText() ([]byte, error) {
	return []byte(d.ToString()), nil
}

func (d *Die) UnmarshalText(text []byte) error {
	die, err := DieFromString(string(text))
	if err != nil {
		return err
	}
	*d = die
	return nil
}
