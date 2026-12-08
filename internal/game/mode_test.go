package game

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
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
	s, err := fac.NewState(state.StateConfig{Area: TestWorld.NewDungeon()})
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
	if err := s.Area.PlaceActor(alice.ID(), types.Pos{X: 1, Y: 1}); err != nil {
		t.Fatalf("PlaceActor Alice: %v", err)
	}
	g.AddController(alice.ID(), testPlayer(alice.ID()))

	bob, err := fac.NewActor(map[string]any{"name": "Bob", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30), "groups": enemyGroups})
	if err != nil {
		t.Fatalf("NewActor Bob: %v", err)
	}
	if err := s.AddActor(bob); err != nil {
		t.Fatalf("AddActor Bob: %v", err)
	}
	if err := s.Area.PlaceActor(bob.ID(), types.Pos{X: 3, Y: 3}); err != nil {
		t.Fatalf("PlaceActor Bob: %v", err)
	}
	g.AddController(bob.ID(), controller.NewAI(bob.ID()))

	g.StartCombat([]types.ActorID{alice.ID(), bob.ID()})
	g.SetPlayerIDs([]types.ActorID{alice.ID()})
	return g, alice.ID(), bob.ID()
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
	g.ApplyEvents(events.DealDamage{DefenderID: bobID, Amount: 999})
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
	g.ApplyEvents(events.DealDamage{DefenderID: bobID, Amount: 999})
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

// TestModeStart_StartsFirstActorsTurn: starting combat or exploration starts the
// first actor's turn (fresh budget) and leaves everyone else's turn alone.
func TestModeStart_StartsFirstActorsTurn(t *testing.T) {
	cases := []struct {
		name  string
		start func(g *Game, ids []types.ActorID) []types.ActorID
		mode  Mode
	}{
		{"combat", func(g *Game, ids []types.ActorID) []types.ActorID {
			g.StartCombat(ids)
			return g.combat.order
		}, CombatMode},
		{"exploration", func(g *Game, ids []types.ActorID) []types.ActorID {
			g.StartExploration(ids)
			return g.exploration.order
		}, ExplorationMode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, aliceID, bobID := newModeGame(t)
			for _, id := range []types.ActorID{aliceID, bobID} {
				g.ApplyEvents(events.TurnBudgetSpent{ActorID: id, Cost: types.CostBonusAction})
			}

			order := tc.start(g, []types.ActorID{aliceID, bobID})

			if g.mode != tc.mode {
				t.Fatalf("mode = %v, want %v", g.mode, tc.mode)
			}
			first, second := order[0], order[1]
			if g.CurrentActor() != first {
				t.Errorf("current actor = %d, want %d", g.CurrentActor(), first)
			}
			if b := g.state.Actors[first].TurnBudget(); !reflect.DeepEqual(b, types.TurnBudget{}) {
				t.Errorf("first actor's budget = %+v, want fresh", b)
			}
			if !g.state.Actors[second].TurnBudget().BonusActionUsed {
				t.Error("second actor's turn must not start yet: Bonus Action was reset")
			}
		})
	}
}
