package resolve

import (
	"errors"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
)

var ErrUnknownIntent = errors.New("unknown intent type")

// Result is what a resolver decided. Events are decided changes. Next holds
// follow-up intents, resolved later against the state the events and their
// reaction windows leave behind.
type Result struct {
	Events []events.Event
	Next   []intent.Intent
}

// Route dispatches intent i to its resolver and returns the resolver's result.
// It is a stateless mapping: it never applies events, collects reactions or
// runs follow-ups. That scheduling belongs to the caller (game).
func Route(ctx Ctx, i intent.Intent) (Result, error) {
	switch v := i.(type) {
	case intent.IntentAttack:
		return ResolveAttackIntent(ctx, v)
	case intent.IntentAttackRoll:
		return ResolveAttackRollIntent(ctx, v)
	case intent.IntentSpellAttack:
		return ResolveSpellAttackIntent(ctx, v)
	case intent.IntentActivate:
		return ResolveActivateIntent(ctx, v)
	case intent.IntentMove:
		return ResolveMoveIntent(ctx, v)
	case intent.IntentReact:
		return ResolveReactIntent(ctx, v)
	case intent.IntentStartTurn:
		return ResolveStartTurnIntent(ctx, v)
	case intent.IntentEndTurn:
		return ResolveEndTurnIntent(ctx, v)
	case intent.IntentCast:
		return ResolveCastIntent(ctx, v)
	case intent.IntentUnequip:
		return ResolveUnequipIntent(ctx, v)
	case intent.IntentEquip:
		return ResolveEquipIntent(ctx, v)
	default:
		return Result{}, ErrUnknownIntent
	}
}
