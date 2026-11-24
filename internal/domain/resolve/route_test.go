package resolve

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestRoute_UnknownIntent(t *testing.T) {
	_, err := Route(Ctx{}, intent.IntentEffect{})
	if !errors.Is(err, ErrUnknownIntent) {
		t.Errorf("expected ErrUnknownIntent, got %v", err)
	}
}

// TestRoute_ReachesResolver verifies a known intent is dispatched to its resolver:
// the error is the resolver's lookup failure, not ErrUnknownIntent.
func TestRoute_ReachesResolver(t *testing.T) {
	ctx := Ctx{
		TurnEnderLookup: func(types.ActorID) (TurnEnder, bool) { return nil, false },
	}
	_, err := Route(ctx, intent.IntentEndTurn{TargetActorID: 1})
	if err == nil {
		t.Fatal("expected the resolver's lookup error")
	}
	if errors.Is(err, ErrUnknownIntent) {
		t.Errorf("IntentEndTurn was not routed to its resolver: %v", err)
	}
}
