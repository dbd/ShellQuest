package game

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/state"
)

func (g *Game) Apply(evs []events.Event) []events.Event {
	queue := []events.Event{}
	queue = append(queue, evs...)
	for len(queue) > 0 {
		ev := queue[0]
		queue = queue[1:]
		if died, ok := ev.(events.ActorDied); ok {
			if a, exists := g.state.Actors[died.ActorID]; exists {
				g.sink.Emit(NewActorDiedEvent(died.ActorID, a.Name()))
			}
		}
		queue = append(state.Reduce(g.state, ev), queue...)
	}
	return evs
}
