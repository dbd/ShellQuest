package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveMoveIntent(ctx Ctx, intent intent.IntentMove) ([]events.Event, error) {
	evts := []events.Event{
		events.TurnBudgetSpent{ActorID: intent.TargetActorID, Cost: types.CostMovement, Distance: types.DistanceTiles(1)},
	}
	pos, ok := ctx.ActorPosLookup(intent.TargetActorID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup mover in the world: %d", intent.TargetActorID)
	}
	if ok := intent.TargetPos.IsAdjacent8(pos); !ok {
		return nil, fmt.Errorf("actor is trying to move to a non adjacent tile")
	}
	evts = append(evts, events.Move{TargetActorID: intent.TargetActorID, TargetPos: intent.TargetPos, FromPos: pos})
	return evts, nil
}
