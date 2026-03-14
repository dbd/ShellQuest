package dice

// Die represents a die type by its number of sides
type Die int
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

func RepeatDie(d Die, n int) []Die {
	out := make([]Die, n)
	for i := range out {
		out[i] = d
	}
	return out
}
