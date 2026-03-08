package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	featureclass "github.com/dbd/ShellQuest/internal/domain/feature/class"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// StateConfig holds configuration for creating a state
type StateConfig struct {
	// Empty for now but will be for unmarshalling the save state
}

// NewState creates a new game state with all feature factories registered.
func (f *Factory) NewState(cfg StateConfig) (*State, error) {
	reg := feature.NewRegistry()
	if err := featureclass.RegisterAll(reg); err != nil {
		return nil, fmt.Errorf("register class features: %w", err)
	}
	if err := featureeffects.RegisterAll(reg); err != nil {
		return nil, fmt.Errorf("register effect features: %w", err)
	}

	s := &State{Actors: make(map[types.ActorID]*Actor)}
	s.Features = *reg
	return s, nil
}
