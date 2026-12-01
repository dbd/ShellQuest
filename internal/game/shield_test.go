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

// shieldScene is a wizard Wiz at (2,1) with Shield prepared and AC 10, and a
// goblin Gob adjacent at (3,1). Every d20 rolls d20. windows counts the attack
// windows Wiz answered.
type shieldScene struct {
	g        *Game
	wiz, gob types.ActorID
	shield   types.FeatureInstanceID
	windows  int
}

func newShieldScene(t *testing.T, d20 int, slots [10]int) *shieldScene {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	st, err := fac.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	g := NewGame(Config{RNG: rand.NewFixed(d20), Seed: 1, Sink: trace.NopSink{}}, st)
	sc := &shieldScene{g: g}

	place := func(b *dummies.ActorBuilder, pos types.Pos) *state.Actor {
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
		return a
	}
	wiz := place(dummies.Actor().Name("Wiz").HP(30).Groups(playerGroups...).
		Stats(types.Stats{Str: 10, Dex: 10, Con: 10, Int: 16, Wis: 10, Cha: 10}).
		Class(types.ClassWizard, 1).
		KnownSpells(types.ClassWizard, types.SpellShield).
		PreparedSpells(types.ClassWizard, types.SpellShield).
		SpellSlots(slots), types.Pos{X: 2, Y: 1})
	gob := place(dummies.Actor().Name("Gob").HP(30).Groups(enemyGroups...), types.Pos{X: 3, Y: 1})
	sc.wiz, sc.gob = wiz.ID(), gob.ID()
	for _, h := range hooks.Of[hooks.Reaction](wiz.Hooks()) {
		if h.ReactionSpec().Spell == types.SpellShield {
			sc.shield = h.ID()
		}
	}
	if sc.shield == types.InvalidFeatureInstanceID {
		t.Fatal("setup: preparing Shield gave Wiz no Shield reaction")
	}
	g.StartCombat([]types.ActorID{sc.gob, sc.wiz})
	g.combat.order = []types.ActorID{sc.gob, sc.wiz}
	return sc
}

// castShield makes Wiz answer every attack on it with Shield at slot 1, and
// nothing else.
func (sc *shieldScene) castShield() {
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		if a, ok := ev.(events.Attack); ok && actorID == sc.wiz && a.DefenderID == sc.wiz {
			sc.windows++
			return sc.shieldIntent(ev), true
		}
		return nil, false
	}
}

func (sc *shieldScene) shieldIntent(ev events.Event) intent.IntentReact {
	return intent.IntentReact{ReactorActorID: sc.wiz, FeatureInstanceID: sc.shield, Event: ev, ClassKey: types.ClassWizard, SlotLevel: 1}
}

// decline makes nobody react.
func (sc *shieldScene) decline() {
	sc.g.react = func(trace.Sink, types.ActorID, events.Event) (intent.Intent, bool) { return nil, false }
}

func (sc *shieldScene) attack(t *testing.T) []events.Event {
	t.Helper()
	evts, err := sc.g.Apply(trace.NopSink{}, intent.IntentAttack{
		AttackerID: sc.gob, DefenderID: sc.wiz,
		Cost: []types.ActionCost{types.CostAction, types.CostAttack},
	})
	if err != nil {
		t.Fatalf("Apply attack: %v", err)
	}
	return evts
}

func (sc *shieldScene) wizard() *state.Actor { return sc.g.state.Actors[sc.wiz] }

func hits(evts []events.Event, defender types.ActorID) bool {
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok && d.DefenderID == defender {
			return true
		}
	}
	return false
}

func attackRolls(evts []events.Event) []events.Attack {
	var out []events.Attack
	for _, e := range evts {
		if a, ok := e.(events.Attack); ok {
			out = append(out, a)
		}
	}
	return out
}

// TestShield_TurnsHitIntoMiss: an 11 hits AC 10 but not AC 15. Shield is cast
// in the attack's window and the attack misses, rolled once and never
// rerolled.
func TestShield_TurnsHitIntoMiss(t *testing.T) {
	probe := newShieldScene(t, 11, [10]int{1: 2})
	probe.decline()
	if !hits(probe.attack(t), probe.wiz) {
		t.Fatal("setup: want the 11 to hit Wiz without Shield")
	}

	sc := newShieldScene(t, 11, [10]int{1: 2})
	sc.castShield()
	evts := sc.attack(t)
	if hits(evts, sc.wiz) {
		t.Errorf("want Shield to turn the hit into a miss, got %v", evts)
	}
	if n := len(attackRolls(evts)); n != 1 {
		t.Errorf("want the attack rolled once, got %d", n)
	}
	if sc.windows != 1 {
		t.Errorf("want one window for the attack, got %d", sc.windows)
	}
	if !sc.wizard().HasEffect(types.EffectShielded) {
		t.Error("want Wiz shielded")
	}
}

// TestShield_HitStands: Shield doesn't help against a natural 20 or a total of
// AC+5 or more, and a declined Shield leaves the hit.
func TestShield_HitStands(t *testing.T) {
	cases := []struct {
		name    string
		d20     int
		shields bool
	}{
		{"natural 20", 20, true},
		{"total at least AC+5", 19, true},
		{"declined", 11, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newShieldScene(t, tc.d20, [10]int{1: 2})
			if tc.shields {
				sc.castShield()
			} else {
				sc.decline()
			}
			if evts := sc.attack(t); !hits(evts, sc.wiz) {
				t.Errorf("want the hit to stand, got %v", evts)
			}
		})
	}
}

// TestShield_SpendsReactionAndSlot: the cast spends Wiz's reaction once and a
// level 1 slot, and never the action.
func TestShield_SpendsReactionAndSlot(t *testing.T) {
	sc := newShieldScene(t, 11, [10]int{1: 2})
	sc.castShield()
	sc.attack(t)

	b := sc.wizard().TurnBudget()
	if !b.ReactionUsed || b.ActionsUsed != 0 {
		t.Errorf("want only the reaction spent, got %+v", b)
	}
	if slots := sc.wizard().SpellSlotsRemaining(); slots[1] != 1 {
		t.Errorf("want one level 1 slot spent, got %v", slots)
	}
}

// TestShield_LastsUntilWizardsTurn: the +5 holds against a later attack
// before Wiz's turn, with no second cast, and ends when Wiz's turn starts.
func TestShield_LastsUntilWizardsTurn(t *testing.T) {
	sc := newShieldScene(t, 11, [10]int{1: 2})
	sc.castShield()
	sc.attack(t)

	// Gob has spent its action, so the second attack is one already paid for.
	sc.decline()
	evts, err := sc.g.Apply(trace.NopSink{}, intent.IntentAttack{AttackerID: sc.gob, DefenderID: sc.wiz})
	if err != nil {
		t.Fatalf("Apply second attack: %v", err)
	}
	if hits(evts, sc.wiz) {
		t.Errorf("want the second attack to miss the shielded Wiz, got %v", evts)
	}

	if _, err := sc.g.Apply(trace.NopSink{}, intent.IntentStartTurn{ActorID: sc.wiz, TurnNumber: 2}); err != nil {
		t.Fatalf("Apply start turn: %v", err)
	}
	if sc.wizard().HasEffect(types.EffectShielded) {
		t.Error("want Shield ended at the start of Wiz's turn")
	}
}

// TestShield_AgainstOpportunityAttack: Wiz moves away and provokes Gob's
// Opportunity Attack. Shield answers it in the nested window.
func TestShield_AgainstOpportunityAttack(t *testing.T) {
	sc := newShieldScene(t, 11, [10]int{1: 2})
	oa := types.InvalidFeatureInstanceID
	for _, h := range hooks.Of[hooks.Reaction](sc.g.state.Actors[sc.gob].Hooks()) {
		if h.ReactionSpec().Trigger == types.TriggerLeavesReach {
			oa = h.ID()
		}
	}
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		switch e := ev.(type) {
		case events.Move:
			if actorID == sc.gob {
				return intent.IntentReact{ReactorActorID: sc.gob, FeatureInstanceID: oa, Event: ev}, true
			}
		case events.Attack:
			if actorID == sc.wiz && e.DefenderID == sc.wiz {
				return sc.shieldIntent(ev), true
			}
		}
		return nil, false
	}

	evts, err := sc.g.Apply(trace.NopSink{}, intent.IntentMove{TargetActorID: sc.wiz, TargetPos: types.Pos{X: 1, Y: 1}})
	if err != nil {
		t.Fatalf("Apply move: %v", err)
	}
	if attacksOn(evts, sc.gob, sc.wiz) != 1 {
		t.Fatalf("setup: want Gob's Opportunity Attack, got %v", evts)
	}
	if hits(evts, sc.wiz) {
		t.Errorf("want Shield to turn the Opportunity Attack into a miss, got %v", evts)
	}
}

// TestShield_NoSlot: with no slot left, Shield is still listed when Wiz is
// hit, unavailable with the reason.
func TestShield_NoSlot(t *testing.T) {
	sc := newShieldScene(t, 11, [10]int{})
	ev := events.Attack{AttackerID: sc.gob, DefenderID: sc.wiz, Roll: types.RollOutcome{Success: true}}
	turn := controller.TurnCtx{ActorID: sc.wiz, State: sc.g.state}
	for _, o := range controller.ReactionOptions(turn, ev) {
		if o.ID == sc.shield {
			if o.Available() {
				t.Error("want Shield unavailable with no slot")
			}
			return
		}
	}
	t.Error("want Shield listed")
}
