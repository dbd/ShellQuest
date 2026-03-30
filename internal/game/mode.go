package game

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Mode int

const (
	CombatMode Mode = iota + 1
	ExplorationMode
)

func (g *Game) checkTransition() {
	switch g.mode {
	case CombatMode:
		if g.allEnemiesDead() {
			var playerIDs []types.ActorID
			for _, ctrl := range g.controllers {
				if _, ok := ctrl.(*controller.PlayerController); ok {
					playerIDs = append(playerIDs, ctrl.ID())
				}
			}
			g.mode = ExplorationMode
			g.EndCombat()
			g.StartExploration(playerIDs)
		}
	}

}

func (g *Game) allEnemiesDead() bool {
	for _, eID := range g.allEnemies() {
		if !g.state.Actors[eID].IsDead() {
			return false
		}
	}
	return true
}

func (g *Game) allCombatants() []types.ActorID {
	var combatants []types.ActorID
	for _, ctrl := range g.controllers {
		if _, ok := ctrl.(*controller.PlayerController); ok {
			combatants = append(combatants, ctrl.ID())
		}
	}
	for _, a := range g.state.Actors {
		if slices.Contains(combatants, a.ID()) {
			continue
		}
		if a.IsDead() {
			continue
		}
		for _, playerID := range combatants {
			if rules.IsHostile(a, g.state.Actors[playerID]) {
				combatants = append(combatants, a.ID())
			}

		}
	}
	return combatants
}

func (g *Game) allEnemies() []types.ActorID {
	var enemies []types.ActorID
	var playerIDs []types.ActorID
	for _, ctrl := range g.controllers {
		if _, ok := ctrl.(*controller.PlayerController); ok {
			playerIDs = append(playerIDs, ctrl.ID())
		}
	}
	for _, a := range g.state.Actors {
		if slices.Contains(playerIDs, a.ID()) {
			continue
		}
		for _, playerID := range playerIDs {
			if rules.IsHostile(a, g.state.Actors[playerID]) {
				enemies = append(enemies, a.ID())
			}
		}
	}
	return enemies
}
