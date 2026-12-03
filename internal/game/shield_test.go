package game

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
	"github.com/dbd/ShellQuest/internal/trace"
)

// TestShield_TurnsHitIntoMiss: Gob's 11 hits Wiz's AC 10. Wiz, a player, is
// asked in the attack's window and answers through the server with Shield at
// slot 1, as the client sends it. The cast lands before the attack-roll stage,
// which reads the +5 and misses on the same roll.
func TestShield_TurnsHitIntoMiss(t *testing.T) {
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	st, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	g := NewGame(Config{RNG: rand.NewFixed(11), Seed: 1, Sink: trace.NopSink{}}, st)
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
		return a
	}
	wiz := place(dummies.Actor().Name("Wiz").HP(30).Groups(playerGroups...).
		Stats(types.Stats{Str: 10, Dex: 10, Con: 10, Int: 16, Wis: 10, Cha: 10}).
		Class(types.ClassWizard, 1).
		KnownSpells(types.ClassWizard, types.SpellShield).
		PreparedSpells(types.ClassWizard, types.SpellShield).
		SpellSlots([10]int{1: 2}), types.Pos{X: 1, Y: 1})
	gob := place(dummies.Actor().Name("Gob").HP(30).Groups(enemyGroups...), types.Pos{X: 2, Y: 1})
	g.AddController(gob.ID(), controller.NewAI(gob.ID()))
	g.SetPlayerIDs([]types.ActorID{wiz.ID()})
	g.StartCombat([]types.ActorID{gob.ID(), wiz.ID()})

	var shield types.FeatureInstanceID
	for _, h := range hooks.Of[hooks.Reaction](wiz.Hooks()) {
		if _, ok := h.(*feature.SpellReaction); ok {
			shield = h.ID()
		}
	}
	s, _, evts := newTestServer(g)
	s.playerInputs[wiz.ID()] = make(chan intent.Intent, 1)
	s.playerInputs[wiz.ID()] <- intent.IntentReact{FeatureInstanceID: shield, SpellKey: types.SpellShield, ClassKey: types.ClassWizard, SlotLevel: 1}

	applied, err := g.Apply(trace.NopSink{}, intent.IntentAttack{
		AttackerID: gob.ID(), DefenderID: wiz.ID(),
		Cost: []types.ActionCost{types.CostAction, types.CostAttack},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}

	var rolls []events.Attack
	for _, e := range applied {
		if a, ok := e.(events.Attack); ok {
			rolls = append(rolls, a)
		}
	}
	if len(rolls) != 1 || !rolls[0].Roll.Success {
		t.Fatalf("want one attack roll that hit AC 10, got %v", rolls)
	}
	if r, ok := (<-evts).(EventReaction); !ok || r.ActorID != wiz.ID() {
		t.Errorf("want Wiz asked to react, got %+v", r)
	}
	if !wiz.HasEffect(types.EffectShielded) {
		t.Fatalf("want Wiz shielded, got %v", applied)
	}
	if indexOf[events.DealDamage](applied) >= 0 {
		t.Errorf("want Shield to turn the hit into a miss, got %v", applied)
	}
}
