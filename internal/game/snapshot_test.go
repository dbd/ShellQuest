package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/game"
)

func TestSnapshot_CombatMode_HasActors(t *testing.T) {
	g, playerID, aiID := newCombatGame(t)
	snap := g.Snapshot()
	if _, ok := snap.Actors[playerID]; !ok {
		t.Error("expected player actor in snapshot")
	}
	if _, ok := snap.Actors[aiID]; !ok {
		t.Error("expected AI actor in snapshot")
	}
}

func TestSnapshot_CombatMode_ActorFields(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	snap := g.Snapshot()
	a := snap.Actors[playerID]
	if a.Name != "Alice" {
		t.Errorf("Name: expected Alice, got %q", a.Name)
	}
	if a.HP <= 0 {
		t.Errorf("HP: expected >0, got %d", a.HP)
	}
	if a.Weapon.Name == "" {
		t.Error("WeaponName: expected non-empty (unarmed strike)")
	}
}

func TestSnapshot_ExplorationMode(t *testing.T) {
	g, actorID := newExplorationGame(t)
	snap := g.Snapshot()
	if snap.Mode != game.ExplorationMode {
		t.Errorf("expected ExplorationMode, got %v", snap.Mode)
	}
	if len(snap.Exploration.Order) == 0 {
		t.Error("expected non-empty exploration order")
	}
	if snap.Exploration.Current != actorID {
		t.Errorf("Exploration.Current: expected %d, got %d", actorID, snap.Exploration.Current)
	}
}
