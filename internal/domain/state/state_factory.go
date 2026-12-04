package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// StateConfig holds configuration for creating a state
type StateConfig struct {
	Sink     trace.Sink
	Area     *area.Area
	AreaSpec types.AreaGenerationSpec
}

// NewState creates a new game state with all feature factories registered.
func (f *Factory) NewState(cfg StateConfig) (*State, error) {
	ar := cfg.Area
	if ar == nil {
		return nil, fmt.Errorf("area.Area is required")
	}
	sink := cfg.Sink
	if cfg.Sink == nil {
		sink = trace.NopSink{}
	}
	s := &State{Actors: make(map[types.ActorID]*Actor), Area: ar, AreaSpec: cfg.AreaSpec, Sink: sink}
	if f.FeatureRegistry != nil {
		s.Features = *f.FeatureRegistry
	}
	return s, nil
}
