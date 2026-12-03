package game_test

import (
	"slices"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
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

// newBarbarianGame creates a combat game with a single level 1 Barbarian.
func newBarbarianGame(t *testing.T) (*game.Game, *state.State, types.ActorID) {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	g := game.NewGame(game.Config{RNG: rand.NewSeeded(1), Seed: 1, Sink: trace.NopSink{}}, s)
	a, err := dummies.Actor().Name("Conan").HP(20).Class(types.ClassBarbarian, 1).Build(fac)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if err := s.AddActor(a); err != nil {
		t.Fatalf("AddActor: %v", err)
	}
	if err := s.World.PlaceActor(a.ID(), types.Pos{X: 1, Y: 1}); err != nil {
		t.Fatalf("PlaceActor: %v", err)
	}
	g.AddController(a.ID(), testPlayer(a.ID()))
	g.StartCombat([]types.ActorID{a.ID()})
	return g, s, a.ID()
}

// availableActivations returns the names of the actor's activation options
// that can be chosen now.
func availableActivations(s *state.State, id types.ActorID) []string {
	var names []string
	for _, o := range controller.ActivationOptions(controller.TurnCtx{ActorID: id, State: s}) {
		if o.Available() {
			names = append(names, o.Name)
		}
	}
	return names
}

// TestActivationOptions_RageLifecycle: Rage and Extend Rage are never both
// available, and neither is once the Bonus Action is spent.
func TestActivationOptions_RageLifecycle(t *testing.T) {
	g, s, id := newBarbarianGame(t)
	check := func(step string, wantRage, wantExtend bool) {
		t.Helper()
		names := availableActivations(s, id)
		if got := slices.Contains(names, "Rage"); got != wantRage {
			t.Errorf("%s: Rage available = %v, want %v (available %v)", step, got, wantRage, names)
		}
		if got := slices.Contains(names, "Extend Rage"); got != wantExtend {
			t.Errorf("%s: Extend Rage available = %v, want %v (available %v)", step, got, wantExtend, names)
		}
	}

	check("before raging", true, false)

	var rageID types.FeatureInstanceID
	for _, o := range controller.ActivationOptions(controller.TurnCtx{ActorID: id, State: s}) {
		if o.Name == "Rage" {
			rageID = o.ID
		}
	}
	if _, err := g.Apply(trace.NopSink{}, intent.IntentActivate{TargetActorID: id, FeatureInstanceID: rageID}); err != nil {
		t.Fatalf("Apply rage: %v", err)
	}
	check("after raging, Bonus Action spent", false, false)

	g.ApplyEvents(events.TurnStarted{ActorID: id, TurnNumber: 2})
	check("next turn", false, true)

	g.ApplyEvents(events.TurnBudgetSpent{ActorID: id, Cost: types.CostBonusAction})
	check("next turn, Bonus Action spent", false, false)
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
