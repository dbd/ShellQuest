package state

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type State struct {
	Actors   map[types.ActorID]*Actor
	Features feature.Registry
}

func (s *State) Actor(id types.ActorID) (*Actor, bool) {
	a, ok := s.Actors[id]
	return a, ok
}
