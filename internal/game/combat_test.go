package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/game"
)

func TestStartCombat_SetsMode(t *testing.T) {
	g, _, _ := newCombatGame(t)
	snap := g.Snapshot()
	if snap.Mode != game.CombatMode {
		t.Errorf("expected CombatMode, got %v", snap.Mode)
	}
}

func TestStartCombat_SetsOrder(t *testing.T) {
	g, _, _ := newCombatGame(t)
	snap := g.Snapshot()
	if len(snap.Combat.Order) != 2 {
		t.Errorf("expected 2 actors in combat order, got %d", len(snap.Combat.Order))
	}
	if snap.Combat.Round != 1 {
		t.Errorf("expected round=1, got %d", snap.Combat.Round)
	}
}
