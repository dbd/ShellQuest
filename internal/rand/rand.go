package rand

import (
	"encoding/binary"
	"fmt"
	random "math/rand/v2"
)

// RNG is the randomness interface for domain logic
type RNG interface {
	Intn(n int) int
	Roll(sides int) int
	Seed() uint64
	MarshalState() ([]byte, error)
	RestoreState(data []byte) error
}

// Standard implements RNG using Go's standard random
type Standard struct {
	pcg  *random.PCG
	src  *random.Rand
	seed uint64
}

// New creates a new Standard RNG
func New() *Standard {
	pcg := random.NewPCG(random.Uint64(), random.Uint64())
	return &Standard{
		pcg: pcg,
		src: random.New(pcg),
	}
}

// NewSeeded creates a new Standard RNG with a specific seed
func NewSeeded(seed uint64) *Standard {
	pcg := random.NewPCG(seed, seed)
	return &Standard{
		pcg:  pcg,
		src:  random.New(pcg),
		seed: seed,
	}
}

// MarshalState returns the generator's current position in its sequence.
func (s *Standard) MarshalState() ([]byte, error) {
	return s.pcg.MarshalBinary()
}

// RestoreState moves the generator to a position returned by MarshalState.
func (s *Standard) RestoreState(data []byte) error {
	return s.pcg.UnmarshalBinary(data)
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

// Roll rolls a die with the given number of sides (returns 1 to sides)
func (s *Standard) Seed() uint64 {
	return s.seed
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

// Roll returns the next fixed value (clamped to 1..sides)
func (f *Fixed) Seed() uint64 {
	return 0
}

// MarshalState returns the index of the next fixed value.
func (f *Fixed) MarshalState() ([]byte, error) {
	return binary.BigEndian.AppendUint64(nil, uint64(f.idx)), nil
}

// RestoreState sets the index of the next fixed value.
func (f *Fixed) RestoreState(data []byte) error {
	if len(data) != 8 {
		return fmt.Errorf("fixed rng: state must be 8 bytes, got %d", len(data))
	}
	f.idx = int(binary.BigEndian.Uint64(data))
	return nil
}

func NewUInt64() uint64 {
	return uint64(random.Uint32())<<32 + uint64(random.Uint32())
}
