package game

import (
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type CombatState struct {
	order []types.ActorID // sorted by initiative roll descending; ties broken by ActorID
	index int
	round int
}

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
}
func (g *Game) EndCombat() {}
