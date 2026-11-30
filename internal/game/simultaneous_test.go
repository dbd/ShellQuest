package game

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/trace"
)

// dartScene is a wizard Wiz at (1,1) who knows Magic Missile, and a target B
// at (4,1) with a reaction to taking damage. Both have AI controllers.
type dartScene struct {
	g      *Game
	wiz, b types.ActorID
	rebuke *scriptedReaction
}

func newDartScene(t *testing.T, bHP int) *dartScene {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	st, err := fac.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	g := NewGame(Config{RNG: rand.NewFixed(20), Seed: 1, Sink: trace.NopSink{}}, st)
	sc := &dartScene{g: g, rebuke: newScriptedReaction("test.react.rebuke", types.TriggerTookDamage, hooks.ReactionResult{})}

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
		g.AddController(a.ID(), controller.NewAI(a.ID()))
		return a.ID()
	}
	sc.wiz = place(dummies.Actor().Name("Wiz").HP(20).Groups(playerGroups...).
		Stats(types.Stats{Str: 10, Dex: 10, Con: 10, Int: 16, Wis: 10, Cha: 10}).
		Class(types.ClassWizard, 1).
		KnownSpells(types.ClassWizard, types.SpellMagicMissile).
		PreparedSpells(types.ClassWizard, types.SpellMagicMissile).
		SpellSlots([10]int{1: 2}), types.Pos{X: 1, Y: 1})
	sc.b = place(dummies.Actor().Name("B").HP(bHP).Groups(enemyGroups...).Feature(sc.rebuke), types.Pos{X: 4, Y: 1})
	g.StartCombat([]types.ActorID{sc.wiz, sc.b})
	g.combat.order = []types.ActorID{sc.wiz, sc.b}
	return sc
}

func (sc *dartScene) cast() intent.IntentCast {
	return intent.IntentCast{
		CasterID:  sc.wiz,
		TargetIDs: []types.ActorID{sc.b, sc.b, sc.b},
		SpellKey:  types.SpellMagicMissile,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
		Cost:      []types.ActionCost{types.CostAction},
	}
}

func darts(evts []events.Event, target types.ActorID) []int {
	var out []int
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok && d.DefenderID == target {
			out = append(out, d.Amount)
		}
	}
	return out
}

// TestApply_ResultIsSimultaneous: a defender hit by three Magic Missile darts
// is first offered a window only after all three have landed.
func TestApply_ResultIsSimultaneous(t *testing.T) {
	sc := newDartScene(t, 100)
	hpAtFirstWindow := -1
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		if _, ok := ev.(events.DealDamage); ok && actorID == sc.b && hpAtFirstWindow < 0 {
			hpAtFirstWindow = sc.g.state.Actors[sc.b].HP()
		}
		return nil, false
	}

	evts, err := sc.g.Apply(trace.NopSink{}, sc.cast())
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	dealt := darts(evts, sc.b)
	if len(dealt) != 3 {
		t.Fatalf("want three darts, got %v", dealt)
	}
	if want := 100 - dealt[0] - dealt[1] - dealt[2]; hpAtFirstWindow != want {
		t.Errorf("want B at %d HP, after every dart, when first offered a window; got %d", want, hpAtFirstWindow)
	}
}

// TestApply_DefenderKilledByLaterDart_NeverReacts: B survives dart 1 but not
// dart 2. All darts land before any window opens, so B is dead when offered
// dart 1's window, isn't asked, and a forced reaction is refused.
func TestApply_DefenderKilledByLaterDart_NeverReacts(t *testing.T) {
	probe := newDartScene(t, 100)
	evts, err := probe.g.Apply(trace.NopSink{}, probe.cast())
	if err != nil {
		t.Fatalf("probe Apply: %v", err)
	}
	perDart := darts(evts, probe.b)[0]

	sc := newDartScene(t, perDart+1)
	newTestServer(sc.g)
	evts, err = sc.g.Apply(trace.NopSink{}, sc.cast())
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !sc.g.state.Actors[sc.b].IsDead() {
		t.Fatalf("setup: want B killed by dart 2, got %v", evts)
	}
	if sc.rebuke.reacted != 0 {
		t.Error("B reacted after being killed by a dart that landed at the same time")
	}

	var firstDart events.Event
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok && d.DefenderID == sc.b {
			firstDart = d
			break
		}
	}
	forced := intent.IntentReact{ReactorActorID: sc.b, FeatureInstanceID: sc.rebuke.ID(), Event: firstDart}
	if _, err := sc.g.Apply(trace.NopSink{}, forced); err == nil {
		t.Error("want a forced reaction from dead B refused")
	}
	if sc.rebuke.reacted != 0 {
		t.Error("a refused reaction ran")
	}
}
