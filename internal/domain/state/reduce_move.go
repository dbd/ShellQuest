package state

import "github.com/dbd/ShellQuest/internal/domain/events"

func reduceMove(s *State, ev events.Move) {
	err := s.World.PlaceActor(ev.TargetActorID, ev.TargetPos)
	if err != nil {
		//emit a trace
	}
}
