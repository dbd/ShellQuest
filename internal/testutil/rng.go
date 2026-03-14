package testutil

// FixedRNG is a deterministic RNG that always returns 1 for any Roll call.
// Satisfies hooks.RNG and dice.RNG interfaces (both require Roll(sides int) int).
type FixedRNG struct{}

func (FixedRNG) Roll(sides int) int { return 1 }

// FixedRNGVal is a deterministic RNG that always returns a configured value.
type FixedRNGVal struct{ Val int }

func (r FixedRNGVal) Roll(sides int) int { return r.Val }

// SeqRNG returns values from Vals in sequence, repeating the last value when exhausted.
type SeqRNG struct {
	Vals []int
	pos  int
}

func (r *SeqRNG) Roll(sides int) int {
	if r.pos >= len(r.Vals) {
		return r.Vals[len(r.Vals)-1]
	}
	v := r.Vals[r.pos]
	r.pos++
	return v
}
