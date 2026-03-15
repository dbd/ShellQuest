package game

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type Snapshot struct {
	Actors        map[types.ActorID]ActorSnapshot
	Mode          Mode
	Combat        CombatSnapshot
	Exploration   ExplorationSnapshot
	WorldSnapshot WorldSnapshot
	LogEvents     []trace.Event
}

type ActorSnapshot struct {
	ID         types.ActorID
	Name       string
	HP         int
	MaxHP      int
	Dead       bool
	WeaponName string
	ArmorName  string
}

type WorldSnapshot struct {
	Width    int
	Height   int
	ActorPos map[types.ActorID]types.Pos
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
	mas := make(map[types.ActorID]ActorSnapshot)
	w := g.state.World
	for _, a := range g.state.Actors {
		as := ActorSnapshot{
			ID:    a.ID(),
			Name:  a.Name(),
			HP:    a.HP(),
			MaxHP: a.MaxHP(),
			Dead:  a.IsDead(),
		}
		if wpn := a.EquippedWeapon(); wpn != nil {
			as.WeaponName = wpn.Name()
		}
		if armr := a.EquippedArmor(); armr != nil {
			as.ArmorName = armr.Name()
		}
		mas[a.ID()] = as
	}
	logs := make([]trace.Event, len(g.capture.Events))
	copy(logs, g.capture.Events)
	g.capture.Reset()
	s := Snapshot{
		Actors:        mas,
		WorldSnapshot: WorldSnapshot{Width: w.Width, Height: w.Height, ActorPos: w.ActorPos},
		LogEvents:     logs,
		Mode:          g.mode,
	}
	switch g.mode {
	case CombatMode:
		g.sink.Emit(&trace.EventRaw{
			Lvl:  trace.Debug,
			Scp:  "snapshot.Snapshot()",
			Name: "build CombatMode snap",
		})
		s.Combat = CombatSnapshot{
			Order:   g.combat.order,
			Current: g.combat.order[g.combat.index],
			Round:   g.combat.round,
		}
	case ExplorationMode:
		g.sink.Emit(&trace.EventRaw{
			Lvl:  trace.Debug,
			Scp:  "snapshot.Snapshot()",
			Name: "build CombatMode snap",
		})
		s.Exploration = ExplorationSnapshot{
			Order:   g.exploration.order,
			Current: g.exploration.order[g.exploration.index],
		}
	}
	return s
}
