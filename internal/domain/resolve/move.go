package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveMoveIntent(ctx Ctx, i intent.IntentMove) ([]events.Event, error) {
	evts := []events.Event{
		events.TurnBudgetSpent{ActorID: i.TargetActorID, Cost: types.CostMovement, Distance: types.DistanceTiles(1)},
	}
	pos, ok := ctx.ActorPosLookup(i.TargetActorID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup mover in the world: %d", i.TargetActorID)
	}
	if ok := i.TargetPos.IsAdjacent8(pos); !ok {
		return nil, fmt.Errorf("actor is trying to move to a non adjacent tile")
	}
	evts = append(evts, events.Move{TargetActorID: i.TargetActorID, TargetPos: i.TargetPos, FromPos: pos})
	return evts, nil
}
