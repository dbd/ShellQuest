package state

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// StateConfig holds configuration for creating a state
type StateConfig struct {
	// Empty for now but will be for unmarshalling the save state
}

// NewState creates a new game state with all feature factories registered.
func (f *Factory) NewState(cfg StateConfig) (*State, error) {
	s := &State{Actors: make(map[types.ActorID]*Actor)}
	if f.FeatureRegistry != nil {
		s.Features = *f.FeatureRegistry
	}
	return s, nil
}
