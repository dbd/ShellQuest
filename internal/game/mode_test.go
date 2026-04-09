package game

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/trace"
)

var (
	playerGroups = []types.GroupKey{types.GroupKeyAdventurer}
	enemyGroups  = []types.GroupKey{types.GroupKeyGoblin}
)

// newModeGame builds a game with a player (Alice) and an AI enemy (Bob).
func newModeGame(t *testing.T) (*Game, types.ActorID, types.ActorID) {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	seed := rand.NewUInt64()
	g := NewGame(Config{RNG: rand.NewSeeded(seed), Seed: seed, Sink: trace.NopSink{}}, s)

	alice, err := fac.NewActor(map[string]any{"name": "Alice", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30), "groups": playerGroups})
	if err != nil {
		t.Fatalf("NewActor Alice: %v", err)
	}
	if err := s.AddActor(alice); err != nil {
		t.Fatalf("AddActor Alice: %v", err)
	}
	if err := s.World.PlaceActor(alice.ID(), types.Pos{X: 1, Y: 1}); err != nil {
		t.Fatalf("PlaceActor Alice: %v", err)
	}
	g.AddController(alice.ID(), controller.NewPlayer(alice.ID(), nil))

	bob, err := fac.NewActor(map[string]any{"name": "Bob", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30), "groups": enemyGroups})
	if err != nil {
		t.Fatalf("NewActor Bob: %v", err)
	}
	if err := s.AddActor(bob); err != nil {
		t.Fatalf("AddActor Bob: %v", err)
	}
	if err := s.World.PlaceActor(bob.ID(), types.Pos{X: 3, Y: 3}); err != nil {
		t.Fatalf("PlaceActor Bob: %v", err)
	}
	g.AddController(bob.ID(), controller.NewAI(bob.ID()))

	g.StartCombat([]types.ActorID{alice.ID(), bob.ID()})
	g.SetPlayerIDs([]types.ActorID{alice.ID()})
	return g, alice.ID(), bob.ID()
}

// newArmedModeGame builds a combat game where both Alice and Bob have a dagger equipped.
func newArmedModeGame(t *testing.T) (*Game, types.ActorID, types.ActorID) {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	seed := rand.NewUInt64()
	g := NewGame(Config{RNG: rand.NewSeeded(seed), Seed: seed, Sink: trace.NopSink{}}, s)

	newArmedActor := func(name string, pos types.Pos, groups []types.GroupKey) types.ActorID {
		t.Helper()
		actor, err := fac.NewActor(map[string]any{
			"name": name, "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30),
			"inventory": []types.ItemSpec{{Key: types.ItemKeyWeaponDagger}},
			"groups":    groups,
		})
		if err != nil {
			t.Fatalf("NewActor %s: %v", name, err)
		}
		if err := s.AddActor(actor); err != nil {
			t.Fatalf("AddActor %s: %v", name, err)
		}
		if err := s.World.PlaceActor(actor.ID(), pos); err != nil {
			t.Fatalf("PlaceActor %s: %v", name, err)
		}
		dagger := actor.Inventory().GetKey(types.ItemKeyWeaponDagger)
		g.Apply([]events.Event{events.EquipItem{TargetID: actor.ID(), ItemID: dagger.ID()}})
		return actor.ID()
	}

	aliceID := newArmedActor("Alice", types.Pos{X: 1, Y: 1}, playerGroups)
	bobID := newArmedActor("Bob", types.Pos{X: 3, Y: 3}, enemyGroups)

	g.AddController(aliceID, controller.NewPlayer(aliceID, nil))
	g.AddController(bobID, controller.NewAI(bobID))
	g.StartCombat([]types.ActorID{aliceID, bobID})
	g.SetPlayerIDs([]types.ActorID{aliceID})
	return g, aliceID, bobID
}

func TestAllEnemies_ReturnsNonPlayers(t *testing.T) {
	g, playerID, bobID := newModeGame(t)
	enemies := g.allEnemies()
	for _, id := range enemies {
		if id == playerID {
			t.Error("player should not appear in enemies")
		}
	}
	found := false
	for _, id := range enemies {
		if id == bobID {
			found = true
		}
	}
	if !found {
		t.Errorf("expected AI actor %d in enemies", bobID)
	}
}

func TestAllEnemiesDead_False_WhenAlive(t *testing.T) {
	g, _, _ := newModeGame(t)
	if g.allEnemiesDead() {
		t.Error("expected allEnemiesDead=false when enemy is alive")
	}
}

func TestAllEnemiesDead_True_WhenDead(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.Apply([]events.Event{events.DealDamage{DefenderID: bobID, Amount: 999}})
	if !g.allEnemiesDead() {
		t.Error("expected allEnemiesDead=true after killing enemy")
	}
}

func TestAllCombatants_IncludesPlayerAndEnemy(t *testing.T) {
	g, playerID, bobID := newModeGame(t)
	combatants := g.allCombatants()
	hasPlayer := false
	hasBob := false
	for _, id := range combatants {
		if id == playerID {
			hasPlayer = true
		}
		if id == bobID {
			hasBob = true
		}
	}
	if !hasPlayer {
		t.Error("expected player in allCombatants")
	}
	if !hasBob {
		t.Error("expected AI enemy in allCombatants")
	}
}

func TestCheckTransition_ToExploration_WhenAllEnemiesDead(t *testing.T) {
	g, playerID, bobID := newModeGame(t)
	g.Apply([]events.Event{events.DealDamage{DefenderID: bobID, Amount: 999}})
	g.checkTransition()
	if g.mode != ExplorationMode {
		t.Errorf("expected ExplorationMode after all enemies dead, got %v", g.mode)
	}
	// Player should still be in exploration order.
	found := false
	for _, id := range g.exploration.order {
		if id == playerID {
			found = true
		}
	}
	if !found {
		t.Error("expected player in exploration order after transition")
	}
}

func TestCheckTransition_NoOp_WhenEnemiesAlive(t *testing.T) {
	g, _, _ := newModeGame(t)
	g.checkTransition()
	if g.mode != CombatMode {
		t.Errorf("expected CombatMode when enemies alive, got %v", g.mode)
	}
}
