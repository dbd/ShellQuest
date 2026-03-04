package state

import "github.com/dbd/ShellQuest/internal/domain/events"

// reduceTurnStarted is a skeleton; per-turn budget resets land here once
// Actor carries action budget state.
func reduceTurnStarted(s *State, ev events.TurnStarted) {}

// reduceTurnEnded is a skeleton.
func reduceTurnEnded(s *State, ev events.TurnEnded) {}

// reduceTurnBudgetSpent is a skeleton.
func reduceTurnBudgetSpent(s *State, ev events.TurnBudgetSpent) {}
