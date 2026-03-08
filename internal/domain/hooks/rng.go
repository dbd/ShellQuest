package hooks

// RNG is the minimal randomness interface needed by hook contexts.
// Satisfied structurally by rand.Standard and rand.Fixed without importing internal/rand.
type RNG interface {
	Roll(sides int) int
}
