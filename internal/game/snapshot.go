package game

import "github.com/dbd/ShellQuest/internal/domain/types"

type Snapshot struct {
	Actors      map[types.ActorID]ActorSnapshot
	Mode        Mode
	Combat      CombatSnapshot
	Exploration ExplorationSnapshot
}

type ActorSnapshot struct {
	ID    types.ActorID
	Name  string
	HP    int
	MaxHP int
	Dead  bool
}

type CombatSnapshot struct {
	Order   []types.ActorID
	Current types.ActorID
	Round   int
}
type ExplorationSnapshot struct {
	Order   []types.ActorID
	Current types.ActorID
}

func (g *Game) Snapshot() Snapshot {
	as := make(map[types.ActorID]ActorSnapshot)
	for _, a := range g.state.Actors {
		as[a.ID()] = ActorSnapshot{
			ID:    a.ID(),
			Name:  a.Name(),
			HP:    a.HP(),
			MaxHP: a.MaxHP(),
			Dead:  a.IsDead(),
		}
	}
	s := Snapshot{Actors: as}
	switch g.mode {
	case CombatMode:
		s.Combat = CombatSnapshot{
			Order:   g.combat.order,
			Current: g.combat.order[g.combat.index],
			Round:   g.combat.round,
		}
	case ExplorationMode:
		s.Exploration = ExplorationSnapshot{
			Order:   g.exploration.order,
			Current: g.exploration.order[g.exploration.index],
		}
	}
	return s
}
