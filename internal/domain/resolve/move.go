package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveMoveIntent(ctx Ctx, i intent.IntentMove) (Result, error) {
	pos, ok := ctx.World.PosOf(i.TargetActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup mover in the world: %d", i.TargetActorID)
	}
	if ok := i.TargetPos.IsAdjacent8(pos); !ok {
		return Result{}, fmt.Errorf("actor is trying to move to a non adjacent tile")
	}
	return Result{Events: []events.Event{
		events.TurnBudgetSpent{ActorID: i.TargetActorID, Cost: types.CostMovement, Distance: types.DistanceTiles(1)},
		events.Move{TargetActorID: i.TargetActorID, TargetPos: i.TargetPos, FromPos: pos},
	}}, nil
}
