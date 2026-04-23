package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/trace"
)

func reduceMove(s *State, ev events.Move) []events.Event {
	s.Sink.Emit(&trace.EventRaw{
		Name: fmt.Sprintf("%d moved", ev.TargetActorID),
		Fields: map[string]any{
			"from": fmt.Sprintf("%d:%d", ev.FromPos.X, ev.FromPos.Y),
			"to":   fmt.Sprintf("%d:%d", ev.TargetPos.X, ev.TargetPos.Y),
		},
	})
	err := s.World.PlaceActor(ev.TargetActorID, ev.TargetPos)
	if err != nil {
		s.Sink.Emit(&trace.EventRaw{
			Lvl:  trace.Debug,
			Scp:  "Server.eventLoop",
			Name: "sending join",
		})
	}
	return nil
}
