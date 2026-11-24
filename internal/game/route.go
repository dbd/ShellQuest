package game

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
)

// Route resolves intent i against the current game state and returns the
// resulting events without applying them.
func (g *Game) Route(i intent.Intent) ([]events.Event, error) {
	return resolve.Route(g.resolveCtx(), i)
}
