package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// ResolveMoveIntent moves the actor one tile. A feature that covers the tile,
// such as Dash once base movement is spent, pays for it; otherwise it is
// spent from movement.
func ResolveMoveIntent(ctx Ctx, i intent.IntentMove) (Result, error) {
	actor, ok := ctx.TurnActorLookup(i.TargetActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup mover: %d", i.TargetActorID)
	}
	pos, ok := ctx.Area.PosOf(i.TargetActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup mover in the area: %d", i.TargetActorID)
	}
	if ok := i.TargetPos.IsAdjacent8(pos); !ok {
		return Result{}, fmt.Errorf("actor is trying to move to a non adjacent tile")
	}
	var budget events.Event = events.TurnBudgetSpent{ActorID: i.TargetActorID, Cost: types.CostMovement, Distance: types.DistanceTiles(1)}
	if cover, ok := rules.MovementCover(actor); ok {
		budget = useFeature(actor.ID(), cover)
	}
	return Result{Events: []events.Event{
		budget,
		events.Move{TargetActorID: i.TargetActorID, TargetPos: i.TargetPos, FromPos: pos},
	}}, nil
}
