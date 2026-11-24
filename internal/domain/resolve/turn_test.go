package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

func TestResolveEndTurnIntent(t *testing.T) {
	fac, s := newTestState(t)
	actor := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 1, Y: 1})
	actorID := actor.ID()

	evts, err := ResolveEndTurnIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentEndTurn{TargetActorID: actorID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 2 {
		t.Fatalf("expected 2 events (TurnEnded + TickEffects), got %d", len(evts))
	}
	te, ok := evts[0].(events.TurnEnded)
	if !ok {
		t.Fatalf("evts[0]: expected TurnEnded, got %T", evts[0])
	}
	if te.ActorID != actorID {
		t.Errorf("TurnEnded.ActorID: expected %d, got %d", actorID, te.ActorID)
	}
	tick, ok := evts[1].(events.TickEffects)
	if !ok {
		t.Fatalf("evts[1]: expected TickEffects, got %T", evts[1])
	}
	if tick.ActorID != actorID {
		t.Errorf("TickEffects.ActorID: expected %d, got %d", actorID, tick.ActorID)
	}
}
