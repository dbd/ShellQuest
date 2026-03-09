package game

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/state"
)

func (g *Game) Apply(evs []events.Event) []events.Event {
	for _, ev := range evs {
		state.Reduce(g.state, ev)
	}
	return evs
}
