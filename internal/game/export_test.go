package game

import "github.com/dbd/ShellQuest/internal/domain/events"

// ApplyEvents reduces evs in order outside any operation: nothing is
// resolved and no window opens. Tests use it to set up state.
func (g *Game) ApplyEvents(evs ...events.Event) []events.Event {
	var applied []events.Event
	for _, ev := range evs {
		applied = append(applied, g.reduce(g.sink, ev)...)
	}
	return applied
}
