package game_test

import (
	"path/filepath"
	"testing"

	"github.com/dbd/ShellQuest/internal/adapters/save"
	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/savedata"
)

func setupCombatGame(t *testing.T) (*game.Game, *state.State, *state.Factory) {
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
	g := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed}, s)

	ba, err := fac.NewActor(map[string]any{"name": "Alice", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30)})
	if err != nil {
		t.Fatalf("NewActor Alice: %v", err)
	}
	if err := s.AddActor(ba); err != nil {
		t.Fatalf("AddActor Alice: %v", err)
	}
	if err := s.World.PlaceActor(ba.ID(), types.Pos{X: 1, Y: 1}); err != nil {
		t.Fatalf("PlaceActor Alice: %v", err)
	}
	g.AddController(ba.ID(), controller.NewPlayer(ba.ID(), nil))

	ga, err := fac.NewActor(map[string]any{"name": "Bob", "hp": 20, "maxHp": 20, "baseMoveSpeed": types.DistanceFeet(30)})
	if err != nil {
		t.Fatalf("NewActor Bob: %v", err)
	}
	if err := s.AddActor(ga); err != nil {
		t.Fatalf("AddActor Bob: %v", err)
	}
	if err := s.World.PlaceActor(ga.ID(), types.Pos{X: 3, Y: 3}); err != nil {
		t.Fatalf("PlaceActor Bob: %v", err)
	}
	g.AddController(ga.ID(), controller.NewAI(ga.ID()))

	g.StartCombat([]types.ActorID{ga.ID(), ba.ID()})
	g.SetPlayerIDs([]types.ActorID{ba.ID()})

	return g, s, fac
}

func TestLoadRoundtrip_Snapshot(t *testing.T) {
	g, s, _ := setupCombatGame(t)

	// capture state before save
	snapBefore := g.Snapshot()
	if len(snapBefore.Combat.Order) == 0 {
		t.Fatal("no combat order before save")
	}

	// save
	gameParams := types.FlattenParams(g.ToParams())
	a, fi, ci, sp, ii, ar := types.CurrentIDCounters()
	counters := savedata.IDCounters{
		Actor: a, FeatureInstance: fi, ClassInstance: ci,
		Spell: sp, ItemInstance: ii, Area: ar,
	}
	path := filepath.Join(t.TempDir(), "save.json")
	if err := save.SaveState(s.Actors, s.World, s.WorldSpec, gameParams, counters, path); err != nil {
		t.Fatalf("SaveState: %v", err)
	}

	// load
	sf, err := save.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	fac2, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory2: %v", err)
	}
	s2, gameParams2, err := save.Reconstruct(sf, fac2)
	if err != nil {
		t.Fatalf("Reconstruct: %v", err)
	}

	var seed uint64
	switch v := gameParams2["rng_seed"].(type) {
	case uint64:
		seed = v
	case float64:
		seed = uint64(v)
	}
	g2 := game.NewGame(game.Config{RNG: rand.NewSeeded(seed), Seed: seed, Params: gameParams2}, s2)

	playerIDs := g2.PlayerIDs()
	if len(playerIDs) == 0 {
		t.Error("player IDs not restored after load")
	}
	playerSet := make(map[types.ActorID]bool)
	for _, id := range playerIDs {
		playerSet[id] = true
	}
	for id := range s2.Actors {
		if playerSet[id] {
			g2.AddController(id, controller.NewPlayer(id, nil))
		} else {
			g2.AddController(id, controller.NewAI(id))
		}
	}

	// this is where main.go segfaults
	snapAfter := g2.Snapshot()

	if snapAfter.Mode != snapBefore.Mode {
		t.Errorf("mode mismatch: before=%v after=%v", snapBefore.Mode, snapAfter.Mode)
	}
	if len(snapAfter.Combat.Order) != len(snapBefore.Combat.Order) {
		t.Errorf("combat order length mismatch: before=%d after=%d",
			len(snapBefore.Combat.Order), len(snapAfter.Combat.Order))
	}
	if snapAfter.Combat.Round != snapBefore.Combat.Round {
		t.Errorf("round mismatch: before=%d after=%d", snapBefore.Combat.Round, snapAfter.Combat.Round)
	}
}
