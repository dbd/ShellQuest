package rand

import (
	random "math/rand/v2"
)

// RNG is the randomness interface for domain logic
type RNG interface {
	Intn(n int) int
	Roll(sides int) int
}

// Standard implements RNG using Go's standard random
type Standard struct {
	src *random.Rand
}

// New creates a new Standard RNG
func New() *Standard {
	return &Standard{
		src: random.New(random.NewPCG(random.Uint64(), random.Uint64())),
	}
}

// NewSeeded creates a new Standard RNG with a specific seed
func NewSeeded(seed uint64) *Standard {
	return &Standard{
		src: random.New(random.NewPCG(seed, seed)),
	}
}

// Intn returns a random number in [0,n)
func (s *Standard) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return s.src.IntN(n)
}

// Roll rolls a die with the given number of sides (returns 1 to sides)
func (s *Standard) Roll(sides int) int {
	if sides <= 0 {
		return 0
	}
	return s.src.IntN(sides) + 1
}

// Fixed is a deterministic RNG for testing
type Fixed struct {
	values []int
	idx    int
}

// NewFixed creates a fixed RNG that returns predetermined values
func NewFixed(values ...int) *Fixed {
	if len(values) == 0 {
		values = []int{10} // default value if none provided
	}
	return &Fixed{values: values}
}

// Intn returns the next fixed value mod n
func (f *Fixed) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	v := f.values[f.idx%len(f.values)]
	f.idx++
	return v % n
}

// Roll returns the next fixed value (clamped to 1..sides)
func (f *Fixed) Roll(sides int) int {
	if sides <= 0 {
		return 0
	}
	v := f.values[f.idx%len(f.values)]
	f.idx++
	// Clamp to valid die range
	result := v % sides
	if result <= 0 {
		result = sides
	}
	return result
}

func NewUInt64() uint64 {
	return uint64(random.Uint32())<<32 + uint64(random.Uint32())
}
