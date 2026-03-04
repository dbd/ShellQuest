package state

import "github.com/dbd/ShellQuest/internal/domain/types"

// ActorConfig holds configuration for creating an actor
type StateConfig struct {
	// Empty for now but will be for unmarshalling the save state
}

// NewActor creates a new actor from configuration
func (f *Factory) NewState(cfg StateConfig) (*State, error) {
	// Create base actor instance
	s := State{Actors: make(map[types.ActorID]*Actor)}

	return &s, nil
}
