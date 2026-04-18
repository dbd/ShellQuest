package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

type State struct {
	Actors    map[types.ActorID]*Actor
	Features  feature.Registry
	World     *world.World
	WorldSpec types.WorldGenerationSpec
	Sink      trace.Sink
}

func (s *State) Actor(id types.ActorID) (*Actor, bool) {
	a, ok := s.Actors[id]
	return a, ok
}

func (s *State) AddActor(a *Actor) error {
	if _, ok := s.Actors[a.ID()]; ok {
		return fmt.Errorf("actorid already exists in state")
	}
	s.Actors[a.ID()] = a
	return nil
}
