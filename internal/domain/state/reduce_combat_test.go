package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestReduceDealDamage(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	Reduce(s, events.DealDamage{DefenderID: actorID, Amount: 5})
	a, _ := s.Actor(actorID)
	if a.HP() != 15 {
		t.Errorf("expected HP=15, got %d", a.HP())
	}
}

func TestReduceDealDamage_UnknownActor_IsNoop(t *testing.T) {
	s, _ := newActorInState(t, 1, 20)
	Reduce(s, events.DealDamage{DefenderID: 99, Amount: 5})
}

// TestReduceActorDied_IsNoop verifies the no-op stub does not mutate HP.
func TestReduceActorDied_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	Reduce(s, events.ActorDied{ActorID: actorID})
	a, _ := s.Actor(actorID)
	if a.IsDead() {
		t.Error("expected actor not dead (hp unchanged)")
	}
}

// TestReduceHitPointsChanged_IsNoop verifies the informational stub does not change HP.
func TestReduceHitPointsChanged_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	Reduce(s, events.HitPointsChanged{ActorID: actorID, Delta: -10, NewHP: 10})
	a, _ := s.Actor(actorID)
	if a.HP() != 20 {
		t.Errorf("expected HP=20 (noop), got %d", a.HP())
	}
}
