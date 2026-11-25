package game

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type CombatState struct {
	order []types.ActorID // sorted by initiative roll descending; ties broken by ActorID
	index int
	round int
}

// StartCombat rolls initiative and starts the first combatant's turn. Starting
// combat begins a new turn, so the first combatant gets TurnStarted like any
// other turn.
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
		g.Apply([]events.Event{events.TurnStarted{ActorID: order[0], TurnNumber: 1}})
	}
}
func (g *Game) EndCombat() {}
