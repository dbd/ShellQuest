package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/trace"
)

func reduceMove(ctx ReduceCtx, s *State, ev events.Move) []events.Event {
	ctx.Sink.Emit(&trace.EventRaw{
		Name: fmt.Sprintf("%d moved", ev.TargetActorID),
		Fields: map[string]any{
			"from": fmt.Sprintf("%d:%d", ev.FromPos.X, ev.FromPos.Y),
			"to":   fmt.Sprintf("%d:%d", ev.TargetPos.X, ev.TargetPos.Y),
		},
	})
	err := s.World.PlaceActor(ev.TargetActorID, ev.TargetPos)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("failed to place actor", err))
	}
	return nil
}

func reducePush(ctx ReduceCtx, s *State, ev events.Push) []events.Event {
	ctx.Sink.Emit(&trace.EventRaw{
		Name: fmt.Sprintf("%d push", ev.TargetActorID),
		Fields: map[string]any{
			"from": fmt.Sprintf("%d:%d", ev.FromPos.X, ev.FromPos.Y),
			"to":   fmt.Sprintf("%d:%d", ev.TargetPos.X, ev.TargetPos.Y),
		},
	})
	err := s.World.PlaceActor(ev.TargetActorID, ev.TargetPos)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("failed to place actor", err))
	}
	return nil
}
