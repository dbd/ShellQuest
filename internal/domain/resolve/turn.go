package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// ResolveStartTurnIntent starts the actor's turn and runs their OnTurnStart
// hooks. A failing hook is logged and never stops the turn from starting.
// Start-of-turn work that has to roll, such as a death save, will come back
// from these hooks as intents in Next, so it is rolled in its own operation.
func ResolveStartTurnIntent(ctx Ctx, i intent.IntentStartTurn) (Result, error) {
	actor, ok := ctx.TurnActorLookup(i.ActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup turn actor: %d", i.ActorID)
	}
	tctx := hooks.TurnCtx{Actor: actor, Turn: i.TurnNumber}
	for _, h := range hooks.Of[hooks.OnTurnStart](actor.Hooks()) {
		if err := h.OnTurnStart(&tctx); err != nil {
			ctx.Sink.Emit(trace.ErrorEvent("start-of-turn hook failed", err))
		}
	}
	return Result{Events: []events.Event{
		events.TurnStarted{ActorID: i.ActorID, TurnNumber: i.TurnNumber},
	}}, nil
}

// ResolveEndTurnIntent ends the actor's turn and runs their OnTurnEnd and
// Dispel hooks. A failing hook is logged and never stops the turn from ending.
func ResolveEndTurnIntent(ctx Ctx, i intent.IntentEndTurn) (Result, error) {
	actor, ok := ctx.TurnActorLookup(i.TargetActorID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup turn actor: %d", i.TargetActorID)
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
		if err := h.OnTurnEnd(&tctx); err != nil {
			ctx.Sink.Emit(trace.ErrorEvent("end-of-turn hook failed", err))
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
	return Result{Events: evts}, nil
}
