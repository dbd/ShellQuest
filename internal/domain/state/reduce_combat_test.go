package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

func newTwoActorState(t *testing.T, aliveID types.ActorID, deadID types.ActorID, aliveGroups, deadGroups []types.GroupKey) *State {
	t.Helper()
	f := &Factory{}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	alive, err := f.NewActor(map[string]any{
		"id": uint64(aliveID), "hp": 20, "maxHp": 20,
		"groups": aliveGroups,
	})
	if err != nil {
		t.Fatalf("NewActor alive: %v", err)
	}
	dead, err := f.NewActor(map[string]any{
		"id": uint64(deadID), "hp": 0, "maxHp": 10,
		"cr":     float64(1),
		"groups": deadGroups,
	})
	if err != nil {
		t.Fatalf("NewActor dead: %v", err)
	}
	s.Actors[aliveID] = alive
	s.Actors[deadID] = dead
	return s
}

func TestReduceDealDamage(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	s.Reduce(reduceCtx(s), events.DealDamage{DefenderID: actorID, Amount: 5})
	a, _ := s.Actor(actorID)
	if a.HP() != 15 {
		t.Errorf("expected HP=15, got %d", a.HP())
	}
}

func TestReduceDealDamage_UnknownActor_IsNoop(t *testing.T) {
	s, _ := newActorInState(t, 1, 20)
	s.Reduce(reduceCtx(s), events.DealDamage{DefenderID: 99, Amount: 5})
}

// TestReduceActorDied_IsNoop verifies the no-op stub does not mutate HP.
func TestReduceActorDied_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	s.Reduce(reduceCtx(s), events.ActorDied{ActorID: actorID})
	a, _ := s.Actor(actorID)
	if a.IsDead() {
		t.Error("expected actor not dead (hp unchanged)")
	}
}

func TestReduceDealDamage_KillsActor_EmitsActorDied(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 5)
	evts := s.Reduce(reduceCtx(s), events.DealDamage{DefenderID: actorID, Amount: 10})
	if len(evts) != 1 {
		t.Fatalf("want 1 ActorDied event, got %d", len(evts))
	}
	died, ok := evts[0].(events.ActorDied)
	if !ok {
		t.Fatalf("evts[0]: want ActorDied, got %T", evts[0])
	}
	if died.ActorID != actorID {
		t.Errorf("ActorDied.ActorID: want %d, got %d", actorID, died.ActorID)
	}
}

func TestReduceDealDamage_AlreadyDead_NoActorDied(t *testing.T) {
	actorID := types.ActorID(1)
	// Start actor already dead (HP=0, IsDead=true before damage).
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	actor, _ := f.NewActor(map[string]any{"id": uint64(actorID), "hp": 0, "maxHp": 10})
	s.Actors[actorID] = actor

	evts := s.Reduce(reduceCtx(s), events.DealDamage{DefenderID: actorID, Amount: 5})
	if len(evts) != 0 {
		t.Errorf("want 0 events when actor was already dead, got %d", len(evts))
	}
}

func TestReduceActorDied_AwardsXPToHostileRecipients(t *testing.T) {
	aliveID := types.ActorID(1)
	deadID := types.ActorID(2)
	// Goblin is hostile to Adventurer; CR=1 → 200 XP.
	s := newTwoActorState(t,
		aliveID, deadID,
		[]types.GroupKey{types.GroupKeyAdventurer},
		[]types.GroupKey{types.GroupKeyGoblin},
	)

	evts := s.Reduce(reduceCtx(s), events.ActorDied{ActorID: deadID})
	if len(evts) != 1 {
		t.Fatalf("want 1 XpGained event, got %d", len(evts))
	}
	xpEvt, ok := evts[0].(events.XpGained)
	if !ok {
		t.Fatalf("evts[0]: want XpGained, got %T", evts[0])
	}
	if xpEvt.ActorID != aliveID {
		t.Errorf("XpGained.ActorID: want %d, got %d", aliveID, xpEvt.ActorID)
	}
	if xpEvt.Amount != 200 {
		t.Errorf("XpGained.Amount: want 200 (CR 1), got %d", xpEvt.Amount)
	}
}

func TestReduceActorDied_NoLivingRecipients_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	evts := s.Reduce(reduceCtx(s), events.ActorDied{ActorID: actorID})
	if len(evts) != 0 {
		t.Errorf("want 0 events with no hostile recipients, got %d", len(evts))
	}
}

func TestReduceActorDied_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	evts := s.Reduce(reduceCtx(s), events.ActorDied{ActorID: 99})
	if len(evts) != 0 {
		t.Errorf("want 0 events for unknown actor, got %d", len(evts))
	}
}

// TestReduceHitPointsChanged_IsNoop verifies the informational stub does not change HP.
func TestReduceHitPointsChanged_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	s.Reduce(reduceCtx(s), events.HitPointsChanged{ActorID: actorID, Delta: -10, NewHP: 10})
	a, _ := s.Actor(actorID)
	if a.HP() != 20 {
		t.Errorf("expected HP=20 (noop), got %d", a.HP())
	}
}
