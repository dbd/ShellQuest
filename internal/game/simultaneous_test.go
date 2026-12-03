package game

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

// TestApply_ResultIsSimultaneous: Wiz casts Magic Missile, all three darts at
// B. B is first offered a window only after all three have landed.
func TestApply_ResultIsSimultaneous(t *testing.T) {
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	st, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	g := NewGame(Config{RNG: rand.NewFixed(20), Seed: 1, Sink: trace.NopSink{}}, st)
	place := func(b *dummies.ActorBuilder, pos types.Pos) types.ActorID {
		a, err := b.Build(fac)
		if err != nil {
			t.Fatalf("Build: %v", err)
		}
		if err := st.AddActor(a); err != nil {
			t.Fatalf("AddActor: %v", err)
		}
		if err := st.World.PlaceActor(a.ID(), pos); err != nil {
			t.Fatalf("PlaceActor: %v", err)
		}
		return a.ID()
	}
	wiz := place(dummies.Actor().Name("Wiz").HP(20).Groups(playerGroups...).
		Stats(types.Stats{Str: 10, Dex: 10, Con: 10, Int: 16, Wis: 10, Cha: 10}).
		Class(types.ClassWizard, 1).
		KnownSpells(types.ClassWizard, types.SpellMagicMissile).
		PreparedSpells(types.ClassWizard, types.SpellMagicMissile).
		SpellSlots([10]int{1: 2}), types.Pos{X: 1, Y: 1})
	b := place(dummies.Actor().Name("B").HP(100).Groups(enemyGroups...), types.Pos{X: 4, Y: 1})
	g.StartCombat([]types.ActorID{wiz, b})

	hpAtFirstWindow := -1
	g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		if _, ok := ev.(events.DealDamage); ok && actorID == b && hpAtFirstWindow < 0 {
			hpAtFirstWindow = g.state.Actors[b].HP()
		}
		return nil, false
	}

	evts, err := g.Apply(trace.NopSink{}, intent.IntentCast{
		CasterID:  wiz,
		TargetIDs: []types.ActorID{b, b, b},
		SpellKey:  types.SpellMagicMissile,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
		Cost:      []types.ActionCost{types.CostAction},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	var dealt []int
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok && d.DefenderID == b {
			dealt = append(dealt, d.Amount)
		}
	}
	if len(dealt) != 3 {
		t.Fatalf("want three darts, got %v", dealt)
	}
	if want := 100 - dealt[0] - dealt[1] - dealt[2]; hpAtFirstWindow != want {
		t.Errorf("want B at %d HP, after every dart, when first offered a window; got %d", want, hpAtFirstWindow)
	}
}
