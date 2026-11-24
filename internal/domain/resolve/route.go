package resolve

import (
	"errors"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
)

var ErrUnknownIntent = errors.New("unknown intent type")

// Route dispatches intent i to its resolver and returns the resolver's events.
// It is a stateless mapping: it never applies events, collects reactions or
// decides what runs next. That scheduling belongs to the caller (game).
func Route(ctx Ctx, i intent.Intent) ([]events.Event, error) {
	switch v := i.(type) {
	case intent.IntentAttack:
		return ResolveAttackIntent(ctx, v)
	case intent.IntentActivate:
		return ResolveActivateIntent(ctx, v)
	case intent.IntentMove:
		return ResolveMoveIntent(ctx, v)
	case intent.IntentReact:
		return ResolveReactIntent(ctx, v)
	case intent.IntentEndTurn:
		return ResolveEndTurnIntent(ctx, v)
	case intent.IntentCast:
		return ResolveCastIntent(ctx, v)
	case intent.IntentUnequip:
		return ResolveUnequipIntent(ctx, v)
	case intent.IntentEquip:
		return ResolveEquipIntent(ctx, v)
	default:
		return nil, ErrUnknownIntent
	}
}
