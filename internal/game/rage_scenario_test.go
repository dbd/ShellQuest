package game

import (
	"testing"
	"time"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

// TestRageScenario_ExplorationToCombat: a raging Barbarian attacks during
// exploration, which starts combat. That attack happened before the
// Barbarian's first combat turn, so it doesn't extend Rage into that turn:
// the turn needs its own attack, or Rage ends.
func TestRageScenario_ExplorationToCombat(t *testing.T) {
	cases := []struct {
		name       string
		attack     bool
		wantRaging bool
	}{
		{"no attack on first combat turn ends rage", false, false},
		{"attack on first combat turn keeps rage", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, barbID, enemyID := newRageExplorationGame(t)
			apply := func(i intent.Intent) {
				t.Helper()
				if _, err := g.Apply(g.sink, i); err != nil {
					t.Fatalf("Apply(%T): %v", i, err)
				}
			}
			barb := g.state.Actors[barbID]

			var rageID types.FeatureInstanceID
			for _, f := range barb.Features() {
				if f.Type() == types.FeatureRage {
					rageID = f.ID()
				}
			}
			apply(intent.IntentActivate{TargetActorID: barbID, FeatureInstanceID: rageID})
			if !barb.HasEffect(types.EffectRaging) {
				t.Fatal("Rage did not start")
			}

			// The exploration attack starts combat and ends the exploration turn.
			s, _, evts := newTestServer(g)
			s.events = evts
			s.playerInputs[barbID] = make(chan intent.Intent, 1)
			s.playerInputs[barbID] <- intent.IntentAttack{AttackerID: barbID, DefenderID: enemyID, Cost: []types.ActionCost{types.CostAction, types.CostAttack}}
			errCh := make(chan error, 1)
			go func() { errCh <- s.runExplorationTurn(ServerCtx{}) }()
			select {
			case err := <-errCh:
				if err != nil {
					t.Fatalf("runExplorationTurn: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("exploration turn did not end when combat started")
			}
			if g.mode != CombatMode {
				t.Fatal("attack during exploration did not start combat")
			}

			// Skip the enemy's turn, if it goes first, without running its AI.
			for g.CurrentActor() != barbID {
				if err := g.AdvanceTurn(); err != nil {
					t.Fatalf("AdvanceTurn: %v", err)
				}
			}

			if tc.attack {
				apply(intent.IntentAttack{AttackerID: barbID, DefenderID: enemyID, Cost: []types.ActionCost{types.CostAction, types.CostAttack}})
			}
			apply(intent.IntentEndTurn{TargetActorID: barbID})

			if got := barb.HasEffect(types.EffectRaging); got != tc.wantRaging {
				t.Errorf("raging = %v, want %v", got, tc.wantRaging)
			}
		})
	}
}

// newRageExplorationGame builds an exploration game with a player Barbarian
// next to a sturdy AI enemy.
func newRageExplorationGame(t *testing.T) (*Game, types.ActorID, types.ActorID) {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	seed := rand.NewUInt64()
	g := NewGame(Config{RNG: rand.NewSeeded(seed), Seed: seed, Sink: trace.NopSink{}}, s)

	add := func(b *dummies.ActorBuilder, pos types.Pos) types.ActorID {
		t.Helper()
		a, err := b.Build(fac)
		if err != nil {
			t.Fatalf("Build: %v", err)
		}
		if err := s.AddActor(a); err != nil {
			t.Fatalf("AddActor: %v", err)
		}
		if err := s.World.PlaceActor(a.ID(), pos); err != nil {
			t.Fatalf("PlaceActor: %v", err)
		}
		return a.ID()
	}
	barbID := add(dummies.Actor().Name("Barb").HP(30).Groups(playerGroups...).Class(types.ClassBarbarian, 1), types.Pos{X: 1, Y: 1})
	enemyID := add(dummies.Actor().Name("Enemy").HP(500).Groups(enemyGroups...), types.Pos{X: 2, Y: 1})

	g.AddController(barbID, testPlayer(barbID))
	g.AddController(enemyID, controller.NewAI(enemyID))
	g.SetPlayerIDs([]types.ActorID{barbID})
	g.StartExploration([]types.ActorID{barbID})
	return g, barbID, enemyID
}
