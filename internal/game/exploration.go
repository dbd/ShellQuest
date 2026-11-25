package game

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// ExplorationState is a stub for non-combat mode.
type ExplorationState struct {
	order []types.ActorID // sorted by initiative roll descending; ties broken by ActorID
	index int
}

// StartExploration sets the exploration order and starts the first actor's
// turn with TurnStarted, like any other turn.
func (g *Game) StartExploration(participants []types.ActorID) {
	var actors []roll.InitiativeRoller
	for _, id := range participants {
		actors = append(actors, g.state.Actors[id])
	}
	order := roll.SortedInititiave(actors, g.rng)
	g.mode = ExplorationMode
	g.exploration = &ExplorationState{
		index: 0,
		order: order,
	}
	if len(order) > 0 {
		g.Apply([]events.Event{events.TurnStarted{ActorID: order[0]}})
	}
}
func (g *Game) EndExploration() {}
