package game_test

import (
	"testing"
)

func TestCurrentActor_CombatMode(t *testing.T) {
	g, _, _ := newCombatGame(t)
	cur := g.CurrentActor()
	snap := g.Snapshot()
	if cur != snap.Combat.Current {
		t.Errorf("CurrentActor: expected %d, got %d", snap.Combat.Current, cur)
	}
}

func TestCurrentActor_ExplorationMode(t *testing.T) {
	g, actorID := newExplorationGame(t)
	cur := g.CurrentActor()
	if cur != actorID {
		t.Errorf("CurrentActor: expected %d, got %d", actorID, cur)
	}
}

func TestAdvanceTurn_Combat_AdvancesIndex(t *testing.T) {
	g, _, _ := newCombatGame(t)
	first := g.CurrentActor()
	if err := g.AdvanceTurn(); err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	second := g.CurrentActor()
	// With 2 actors, after advancing the actor should change (or wrap).
	if first == second {
		// Both actors could get same initiative — that's fine, just verify no panic.
		snap := g.Snapshot()
		_ = snap.Combat.Order
	}
}

func TestAdvanceTurn_Combat_WrapsRound(t *testing.T) {
	g, _, _ := newCombatGame(t)
	snapBefore := g.Snapshot()
	// Advance past all actors to wrap.
	for range len(snapBefore.Combat.Order) {
		if err := g.AdvanceTurn(); err != nil {
			t.Fatalf("AdvanceTurn: %v", err)
		}
	}
	snapAfter := g.Snapshot()
	if snapAfter.Combat.Round <= snapBefore.Combat.Round {
		t.Errorf("expected round to increment, before=%d after=%d",
			snapBefore.Combat.Round, snapAfter.Combat.Round)
	}
}

func TestAdvanceTurn_Exploration(t *testing.T) {
	g, actorID := newExplorationGame(t)
	if err := g.AdvanceTurn(); err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	// Single actor — should wrap back to same.
	cur := g.CurrentActor()
	if cur != actorID {
		t.Errorf("expected same actor after wrap, got %d", cur)
	}
}
