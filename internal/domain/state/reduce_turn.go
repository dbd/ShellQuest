package state

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// reduceTurnStarted is a skeleton; per-turn budget resets land here once
// Actor carries action budget state.
func reduceTurnStarted(s *State, ev events.TurnStarted) {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return
	}
	a.actionEconomy = types.TurnBudget{}
}

// reduceTurnEnded is a skeleton.
func reduceTurnEnded(s *State, ev events.TurnEnded) {}

// reduceTurnBudgetSpent is a skeleton.
func reduceTurnBudgetSpent(s *State, ev events.TurnBudgetSpent) {
	a := actorFor(s, ev.ActorID)
	if a == nil {
		return
	}
	switch ev.Cost {
	case types.CostAction:
		a.useAction()
	case types.CostBonusAction:
		a.useBonusAction()
	case types.CostAttack:
		a.useAttack()
	case types.CostReaction:
		a.useReaction()
	case types.CostMovement:
		a.useMovement(ev.Distance)
	}
}
