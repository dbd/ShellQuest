package game

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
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

// AdvanceTurn moves to the next actor in the turn order and starts their turn.
// game decides when a turn starts; the domain decides what starting it means.
func (g *Game) AdvanceTurn() error {
	switch g.mode {
	case CombatMode:
		if g.combat.index+1 >= len(g.combat.order) {
			g.combat.round += 1
			g.combat.index = 0
		} else {
			g.combat.index += 1
		}
		return g.startTurn(g.combat.round)
	case ExplorationMode:
		if g.exploration.index+1 >= len(g.exploration.order) {
			g.exploration.index = 0
		} else {
			g.exploration.index += 1
		}
		return g.startTurn(0)
	}
	return nil
}

// startTurn applies the current actor's start of turn as its own operation.
func (g *Game) startTurn(turnNumber int) error {
	_, err := g.Apply(g.sink, intent.IntentStartTurn{ActorID: g.CurrentActor(), TurnNumber: turnNumber})
	return err
}
