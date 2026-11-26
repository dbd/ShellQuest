package game

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type CombatState struct {
	order []types.ActorID // sorted by initiative roll descending; ties broken by ActorID
	index int
	round int
}

// StartCombat rolls initiative and starts the first combatant's turn. Starting
// combat begins a new turn, so the first combatant's turn starts like any
// other.
func (g *Game) StartCombat(participants []types.ActorID) {
	var actors []roll.InitiativeRoller
	for _, id := range participants {
		actors = append(actors, g.state.Actors[id])
	}
	order := roll.SortedInititiave(actors, g.rng)
	g.mode = CombatMode

	g.combat = &CombatState{
		index: 0,
		round: 1,
		order: order,
	}
	if len(order) > 0 {
		if err := g.startTurn(1); err != nil {
			g.sink.Emit(trace.ErrorEvent("failed to start the first combat turn", err))
		}
	}
}
func (g *Game) EndCombat() {}
