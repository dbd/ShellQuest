package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/game"
)

func TestStartExploration_SetsMode(t *testing.T) {
	g, _ := newExplorationGame(t)
	snap := g.Snapshot()
	if snap.Mode != game.ExplorationMode {
		t.Errorf("expected ExplorationMode, got %v", snap.Mode)
	}
}
