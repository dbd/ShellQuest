package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

func ResolveEndTurnIntent(ctx Ctx, i intent.IntentEndTurn) (Result, error) {
	var err error
	actor, ok := ctx.TurnEnderLookup(i.TargetActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup turn ender: %d", i.TargetActorID)
	}
	budget := actor.TurnBudget()
	tctx := hooks.TurnCtx{
		Actor:        actor,
		UsedAttack:   budget.AttacksUsed > 0,
		UsedMovement: budget.MovementUsed > 0,
	}
	evts := []events.Event{
		events.TurnEnded{ActorID: i.TargetActorID},
		events.TickEffects{ActorID: i.TargetActorID},
	}
	hs := actor.Hooks()
	for _, h := range hooks.Of[hooks.OnTurnEnd](hs) {
		if er := h.OnTurnEnd(&tctx); er != nil {
			err = utils.WrapError(err, er)
		}
	}
	for _, h := range hooks.Of[hooks.Dispel](hs) {
		res := h.Dispel(&tctx)
		if res.FeatureInstanceID != types.InvalidFeatureInstanceID {
			evts = append(evts, events.ExpireEffect{
				TargetID:         i.TargetActorID,
				SpawnedFeatureID: res.FeatureInstanceID,
				Reason:           res.Reason,
			})
		}
	}
	if err != nil {
		return Result{}, err
	}
	return Result{Events: evts}, nil
}
