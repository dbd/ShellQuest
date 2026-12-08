package state

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// reduceTurnStarted is a skeleton; per-turn budget resets land here once
// Actor carries action budget state.
func reduceTurnStarted(ctx ReduceCtx, s *State, ev events.TurnStarted) []events.Event {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return nil
	}
	a.actionEconomy = types.TurnBudget{}
	ctx.Sink.Emit(&trace.EventRaw{Name: fmt.Sprintf("Turn started for %d", ev.ActorID)})
	ctx.Sink.Emit(NewTurnStartedEvent(ev.ActorID))
	return nil
}

// reduceTurnEnded is a skeleton.
func reduceTurnEnded(ctx ReduceCtx, ev events.TurnEnded) []events.Event {
	ctx.Sink.Emit(&trace.EventRaw{Name: fmt.Sprintf("Turn ended for %d", ev.ActorID)})
	return nil
}

// reduceTurnBudgetSpent is a skeleton.
func reduceTurnBudgetSpent(s *State, ev events.TurnBudgetSpent) []events.Event {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return nil
	}
	switch ev.Cost {
	case types.CostAction:
		a.useAction(ev.Action)
	case types.CostBonusAction:
		a.useBonusAction()
	case types.CostAttack:
		a.useAttack()
	case types.CostReaction:
		a.useReaction()
	case types.CostMovement:
		a.useMovement(ev.Distance)
	}
	return nil
}
