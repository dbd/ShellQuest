package game

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (g *Game) CurrentActor() types.ActorID {
	switch g.mode {
	case CombatMode:
		return g.combat.order[g.combat.index]
	case ExplorationMode:
		return g.exploration.order[g.exploration.index]
	}
	return types.InvalidActorID
}

func (g *Game) AdvanceTurn() error {
	var evts []events.Event
	switch g.mode {
	case CombatMode:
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
	case ExplorationMode:
		evts = append(evts, events.TurnEnded{ActorID: g.CurrentActor()})
		evts = append(evts, events.TickEffects{ActorID: g.CurrentActor()})
		if g.exploration.index+1 >= len(g.exploration.order) {
			g.exploration.index = 0
		} else {
			g.exploration.index += 1
		}
		evts = append(evts, events.TurnStarted{ActorID: g.CurrentActor()})
		g.Apply(evts)
	}
	return nil
}
