package resolve

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
)

func ResolveEndTurnIntent(ctx Ctx, i intent.IntentEndTurn) ([]events.Event, error) {
	evts := []events.Event{
		events.TurnEnded{ActorID: i.TargetActorID},
		events.TickEffects{ActorID: i.TargetActorID},
	}
	return evts, nil
}

