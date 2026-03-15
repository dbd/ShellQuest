package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/trace"
)

func reduceMove(s *State, ev events.Move) {
	err := s.World.PlaceActor(ev.TargetActorID, ev.TargetPos)
	if err != nil {
		s.Sink.Emit(&trace.EventRaw{
			Lvl:  trace.Debug,
			Scp:  "Server.eventLoop",
			Name: "sending join",
		})
	}
}
