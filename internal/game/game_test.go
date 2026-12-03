package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

func TestNewGame(t *testing.T) {
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, _ := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	seed := rand.NewUInt64()
	g := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed}, s)
	if g == nil {
		t.Fatal("expected non-nil game")
	}
}

func TestAddController_Player(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	ctrl, ok := g.ControllerLookup(playerID)
	if !ok {
		t.Fatal("expected player controller registered")
	}
	if ctrl.ID() != playerID {
		t.Errorf("controller ID: expected %d, got %d", playerID, ctrl.ID())
	}
}

func TestAddController_AI(t *testing.T) {
	g, _, aiID := newCombatGame(t)
	ctrl, ok := g.ControllerLookup(aiID)
	if !ok {
		t.Fatal("expected AI controller registered")
	}
	if ctrl.ID() != aiID {
		t.Errorf("controller ID: expected %d, got %d", aiID, ctrl.ID())
	}
}

func TestControllerLookup_NotFound(t *testing.T) {
	g, _, _ := newCombatGame(t)
	_, ok := g.ControllerLookup(types.ActorID(999))
	if ok {
		t.Error("expected false for unknown actor ID")
	}
}

func TestSetPlayerIDs(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	ids := g.PlayerIDs()
	if len(ids) == 0 {
		t.Fatal("expected at least one player ID")
	}
	found := false
	for _, id := range ids {
		if id == playerID {
			found = true
		}
	}
	if !found {
		t.Errorf("player ID %d not in PlayerIDs %v", playerID, ids)
	}
}

func TestCombatantLookup_Found(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	c, ok := g.CombatantLookup(playerID)
	if !ok {
		t.Fatal("expected combatant found")
	}
	if c.ID() != playerID {
		t.Errorf("combatant ID: expected %d, got %d", playerID, c.ID())
	}
}

func TestCombatantLookup_NotFound(t *testing.T) {
	g, _, _ := newCombatGame(t)
	_, ok := g.CombatantLookup(999)
	if ok {
		t.Error("expected not found for unknown ID")
	}
}

func TestActivatorLookup(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	a, ok := g.ActivatorLookup(playerID)
	if !ok {
		t.Fatal("expected activator found")
	}
	if a.ID() != playerID {
		t.Errorf("activator ID: expected %d, got %d", playerID, a.ID())
	}
}

func TestHoarderLookup(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	h, ok := g.HoarderLookup(playerID)
	if !ok {
		t.Fatal("expected hoarder found")
	}
	if h.ID() != playerID {
		t.Errorf("hoarder ID: expected %d, got %d", playerID, h.ID())
	}
}

func TestReactorLookup(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	r, ok := g.ReactorLookup(playerID)
	if !ok {
		t.Fatal("expected reactor found")
	}
	if r.ID() != playerID {
		t.Errorf("reactor ID: expected %d, got %d", playerID, r.ID())
	}
}

func TestTurnActorLookup_Found(t *testing.T) {
	g, playerID, _ := newCombatGame(t)
	ta, ok := g.TurnActorLookup(playerID)
	if !ok {
		t.Fatal("expected TurnActor found")
	}
	if ta.ID() != playerID {
		t.Errorf("TurnActor ID: expected %d, got %d", playerID, ta.ID())
	}
}

func TestTurnActorLookup_NotFound(t *testing.T) {
	g, _, _ := newCombatGame(t)
	_, ok := g.TurnActorLookup(types.ActorID(999))
	if ok {
		t.Error("expected not found for unknown actor ID")
	}
}

func TestAddController_Unknown(t *testing.T) {
	fac, _ := state.NewFactory(nil, nil, nil)
	s, _ := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	seed := rand.NewUInt64()
	g := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed, Sink: trace.NopSink{}}, s)
	id := types.ActorID(99)
	// Adding an unknown (non-player, non-AI) type via the concrete types still registers.
	g.AddController(id, testPlayer(id))
	_, ok := g.ControllerLookup(id)
	if !ok {
		t.Error("expected player controller to be registered")
	}
}
