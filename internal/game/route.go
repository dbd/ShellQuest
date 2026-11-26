package game

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
)

// Route resolves intent i against the current game state and returns the
// result without applying it.
func (g *Game) Route(i intent.Intent) (resolve.Result, error) {
	return resolve.Route(g.resolveCtx(g.sink, 0), i)
}
