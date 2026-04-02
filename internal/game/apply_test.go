package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
)

func TestApply_ReducesState(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	snapBefore := g.Snapshot()
	hpBefore := snapBefore.Actors[playerID].HP

	g.Apply([]events.Event{
		events.DealDamage{DefenderID: playerID, Amount: 5},
	})

	snapAfter := g.Snapshot()
	hpAfter := snapAfter.Actors[playerID].HP
	if hpAfter != hpBefore-5 {
		t.Errorf("expected HP=%d after 5 damage, got %d", hpBefore-5, hpAfter)
	}
}
