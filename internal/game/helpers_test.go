package game_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	_ "github.com/dbd/ShellQuest/internal/testutil/fixtures"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

// testPlayer is a player controller whose callbacks do nothing. NewServer
// replaces it, for an actor in the game's player IDs, with one wired to the
// client.
func testPlayer(id types.ActorID) *controller.PlayerController {
	return controller.NewPlayer(id, func(*types.PromptCtx) {}, func([]types.ControllerOption) {}, func([]types.ControllerOption) {})
}

// newCombatGame creates a minimal game with two actors in combat for testing.
func newCombatGame(t *testing.T) (*game.Game, types.ActorID, types.ActorID) {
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
	g := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed, Sink: trace.NopSink{}}, s)

	alice, err := fac.NewActor(map[string]any{"name": "Alice", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30)})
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

	bob, err := fac.NewActor(map[string]any{"name": "Bob", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30)})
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

// newExplorationGame creates a game in exploration mode with one player.
func newExplorationGame(t *testing.T) (*game.Game, types.ActorID) {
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
	g := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed, Sink: trace.NopSink{}}, s)

	actor, err := fac.NewActor(map[string]any{"name": "Explorer", "hp": 20, "maxHp": 20})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	if err := s.AddActor(actor); err != nil {
		t.Fatalf("AddActor: %v", err)
	}
	if err := s.Area.PlaceActor(actor.ID(), types.Pos{X: 5, Y: 5}); err != nil {
		t.Fatalf("PlaceActor: %v", err)
	}
	g.AddController(actor.ID(), testPlayer(actor.ID()))
	g.StartExploration([]types.ActorID{actor.ID()})
	g.SetPlayerIDs([]types.ActorID{actor.ID()})
	return g, actor.ID()
}
