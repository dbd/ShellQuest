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
func (g *Game) CurrentActor() types.ActorID {
	return g.combat.order[g.combat.index]
}

func (g *Game) AdvanceTurn() error {
	var evts []events.Event
	evts = append(evts, events.TurnEnded{ActorID: g.CurrentActor(), TurnNumber: g.combat.round})
	evts = append(evts, events.TickEffects{ActorID: g.CurrentActor()})
	if g.combat.index+1 >= len(g.combat.order) {
		g.combat.round += 1
		g.combat.index = 0
	} else {
		g.combat.index += 1
	}
	evts = append(evts, events.TurnStarted{ActorID: g.CurrentActor(), TurnNumber: g.combat.round})
	g.Apply(evts)
	return nil
}

func (g *Game) EndCombat() {}
