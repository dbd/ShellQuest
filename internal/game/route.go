package game

import (
	"errors"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
)

var ErrUnknownIntent = errors.New("unknown intent type")

// Route dispatches intent i to the correct resolver, applies the resulting
// events, and returns them.
func (g *Game) Route(i intent.Intent) ([]events.Event, error) {
	var evts []events.Event
	var err error

	switch v := i.(type) {
	case intent.IntentAttack:
		evts, err = resolve.ResolveAttackIntent(g.resolveCtx(), v)
	case intent.IntentActivate:
		evts, err = resolve.ResolveActivateIntent(g.resolveCtx(), v)
	case intent.IntentMove:
		evts, err = resolve.ResolveMoveIntent(g.resolveCtx(), v)
	case intent.IntentReact:
		evts, err = resolve.ResolveReactIntent(g.resolveCtx(), v)
	case intent.IntentEndTurn:
		evts, err = resolve.ResolveEndTurnIntent(g.resolveCtx(), v)
	case intent.IntentCast:
		evts, err = resolve.ResolveCastIntent(g.resolveCtx(), v)
	case intent.IntentUnequip:
		evts, err = resolve.ResolveUnequipIntent(g.resolveCtx(), v)
	case intent.IntentEquip:
		evts, err = resolve.ResolveEquipIntent(g.resolveCtx(), v)
	default:
		return nil, ErrUnknownIntent
	}
	return evts, err
}
