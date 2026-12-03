package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

// StateConfig holds configuration for creating a state
type StateConfig struct {
	Sink      trace.Sink
	World     *world.World
	WorldSpec types.WorldGenerationSpec
}

// NewState creates a new game state with all feature factories registered.
func (f *Factory) NewState(cfg StateConfig) (*State, error) {
	w := cfg.World
	if w == nil {
		return nil, fmt.Errorf("world.World is required")
	}
	sink := cfg.Sink
	if cfg.Sink == nil {
		sink = trace.NopSink{}
	}
	s := &State{Actors: make(map[types.ActorID]*Actor), World: w, WorldSpec: cfg.WorldSpec, Sink: sink}
	if f.FeatureRegistry != nil {
		s.Features = *f.FeatureRegistry
	}
	return s, nil
}
