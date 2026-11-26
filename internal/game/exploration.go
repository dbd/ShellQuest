package game

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// ExplorationState is a stub for non-combat mode.
type ExplorationState struct {
	order []types.ActorID // sorted by initiative roll descending; ties broken by ActorID
	index int
}

// StartExploration sets the exploration order and starts the first actor's
// turn, like any other turn.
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
		if err := g.startTurn(0); err != nil {
			g.sink.Emit(trace.ErrorEvent("failed to start the first exploration turn", err))
		}
	}
}
func (g *Game) EndExploration() {}
