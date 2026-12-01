package controller

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/items/armor"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/trace"
)

const testSpellReaction types.SpellKey = "test.controller.reaction.spell"

func init() {
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{Key: testSpellReaction, Level: 1, Cost: types.CostReaction})
}

// optionStub is a reaction with a configurable spec and CanReact.
type optionStub struct {
	testutil.StubFeature
	spec   hooks.ReactionSpec
	canErr error
}

func newOptionStub(key types.FeatureKey, trigger types.ReactionTrigger) *optionStub {
	id := types.NewFeatureInstanceID()
	return &optionStub{
		StubFeature: testutil.StubFeature{FeatureID: id, FeatureKey: key},
		spec:        hooks.ReactionSpec{FeatureInstanceID: id, Name: string(key), Trigger: trigger},
	}
}

func (s *optionStub) ReactionSpec() hooks.ReactionSpec  { return s.spec }
func (s *optionStub) CanReact(*hooks.ReactionCtx) error { return s.canErr }
func (s *optionStub) React(*hooks.ReactionCtx) (hooks.ReactionResult, error) {
	return hooks.ReactionResult{}, nil
}

// optionsScene places a reactor built from b at (1,1) and a mover at (3,1).
// leave is the mover's move from (2,1), within the reactor's reach, to (3,1).
type optionsScene struct {
	s         *state.State
	reactorID types.ActorID
	moverID   types.ActorID
	leave     events.Move
}

func newOptionsScene(t *testing.T, b *dummies.ActorBuilder, feats ...*optionStub) *optionsScene {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := fac.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	for _, f := range feats {
		b.Feature(f)
	}
	reactor, err := b.HP(20).Build(fac)
	if err != nil {
		t.Fatalf("Build reactor: %v", err)
	}
	mover, err := dummies.Actor().HP(20).Build(fac)
	if err != nil {
		t.Fatalf("Build mover: %v", err)
	}
	for _, p := range []struct {
		a   *state.Actor
		pos types.Pos
	}{{reactor, types.Pos{X: 1, Y: 1}}, {mover, types.Pos{X: 3, Y: 1}}} {
		if err := s.AddActor(p.a); err != nil {
			t.Fatalf("AddActor: %v", err)
		}
		if err := s.World.PlaceActor(p.a.ID(), p.pos); err != nil {
			t.Fatalf("PlaceActor: %v", err)
		}
	}
	return &optionsScene{
		s:         s,
		reactorID: reactor.ID(),
		moverID:   mover.ID(),
		leave:     events.Move{TargetActorID: mover.ID(), FromPos: types.Pos{X: 2, Y: 1}, TargetPos: types.Pos{X: 3, Y: 1}},
	}
}

func (sc *optionsScene) turn() TurnCtx { return TurnCtx{ActorID: sc.reactorID, State: sc.s} }

func (sc *optionsScene) apply(evs ...events.Event) {
	for _, ev := range evs {
		sc.s.Reduce(state.ReduceCtx{Sink: sc.s.Sink}, ev)
	}
}

func optionsByName(opts []types.FeatureOption) map[string]types.FeatureOption {
	m := map[string]types.FeatureOption{}
	for _, o := range opts {
		m[o.Name] = o
	}
	return m
}

func TestReactionOptions_ListsTriggeredWithReasons(t *testing.T) {
	hit := newOptionStub("test.option.hit", types.TriggerHitByAttack)
	refused := newOptionStub("test.option.refused", types.TriggerLeavesReach)
	refused.canErr = errors.New("refused")
	noSlot := newOptionStub("test.option.spell", types.TriggerLeavesReach)
	noSlot.spec.Spell = testSpellReaction
	unprepared := newOptionStub("test.option.unprepared", types.TriggerLeavesReach)
	unprepared.spec.Spell = types.SpellShield
	wizard := dummies.Actor().Class(types.ClassWizard, 1).PreparedSpells(types.ClassWizard, testSpellReaction)
	sc := newOptionsScene(t, wizard, hit, refused, noSlot, unprepared)

	opts := optionsByName(ReactionOptions(sc.turn(), sc.leave))

	if _, ok := opts["test.option.hit"]; ok {
		t.Error("a reaction whose trigger doesn't match must be hidden")
	}
	if _, ok := opts["test.option.unprepared"]; ok {
		t.Error("a reaction spell that isn't prepared must be hidden")
	}
	if got := opts["test.option.spell"].Classes; len(got) != 1 || got[0] != types.ClassWizard {
		t.Errorf("want the spell's option to name the class it's prepared in, got %v", got)
	}
	if oa, ok := opts["Opportunity Attack"]; !ok || !oa.Available() {
		t.Errorf("want Opportunity Attack available, got %+v (listed %v)", oa, ok)
	}
	if got := opts["test.option.refused"].Unavailable; got != "refused" {
		t.Errorf("refusing CanReact: want reason %q, got %q", "refused", got)
	}
	if got := opts["test.option.spell"].Unavailable; got != "no spell slot of level 1 or higher" {
		t.Errorf("missing slot: want the slot reason, got %q", got)
	}
}

func TestReactionOptions_ReactionUsed(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor())
	sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction})

	opts := optionsByName(ReactionOptions(sc.turn(), sc.leave))
	if got := opts["Opportunity Attack"].Unavailable; got != "reaction already used" {
		t.Errorf("want Opportunity Attack listed with %q, got %q", "reaction already used", got)
	}
}

func TestReactionOptions_NoWindow(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor())

	if opts := ReactionOptions(sc.turn(), events.TurnEnded{}); opts != nil {
		t.Errorf("an event with no trigger opens no window, got %v", opts)
	}
	mover := TurnCtx{ActorID: sc.moverID, State: sc.s}
	if opts := ReactionOptions(mover, sc.leave); opts != nil {
		t.Errorf("the initiator gets no window for its own move, got %v", opts)
	}
	if opts := ReactionOptions(TurnCtx{ActorID: sc.reactorID}, sc.leave); opts != nil {
		t.Errorf("no state means no options, got %v", opts)
	}
}

func TestActivationOptions_ListsUnavailableWithReasons(t *testing.T) {
	t.Run("available", func(t *testing.T) {
		sc := newOptionsScene(t, dummies.Actor().Class(types.ClassBarbarian, 1))
		if rage := optionsByName(ActivationOptions(sc.turn()))["Rage"]; !rage.Available() {
			t.Errorf("want Rage available, got %+v", rage)
		}
	})
	t.Run("heavy armor", func(t *testing.T) {
		plate, err := items.NewArmor(*armor.TemplatePlate())
		if err != nil {
			t.Fatalf("NewArmor: %v", err)
		}
		sc := newOptionsScene(t, dummies.Actor().Class(types.ClassBarbarian, 1).Inventory(plate))
		sc.apply(events.EquipItem{TargetID: sc.reactorID, Item: plate})
		if sc.s.Actors[sc.reactorID].EquippedArmor() == nil {
			t.Fatal("setup: plate not equipped")
		}
		if got := optionsByName(ActivationOptions(sc.turn()))["Rage"].Unavailable; got != "can't rage while wearing heavy armor" {
			t.Errorf("want Rage listed with the heavy-armor reason, got %q", got)
		}
	})
	t.Run("bonus action spent", func(t *testing.T) {
		sc := newOptionsScene(t, dummies.Actor().Class(types.ClassBarbarian, 1))
		sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostBonusAction})
		if got := optionsByName(ActivationOptions(sc.turn()))["Rage"].Unavailable; got != "bonus action already used this turn" {
			t.Errorf("want Rage listed with the bonus-action reason, got %q", got)
		}
	})
}

func reactCtx(emitted *[]intent.Intent, next func() intent.Intent) ControllerCtx {
	return ControllerCtx{
		Sink:       trace.NopSink{},
		Emit:       func(i intent.Intent) { *emitted = append(*emitted, i) },
		Done:       func() {},
		NextIntent: next,
	}
}

func TestAIController_React_TakesFirstAvailable(t *testing.T) {
	refused := newOptionStub("test.option.refused", types.TriggerLeavesReach)
	refused.canErr = errors.New("refused")
	sc := newOptionsScene(t, dummies.Actor(), refused)
	oaID := optionsByName(ReactionOptions(sc.turn(), sc.leave))["Opportunity Attack"].ID

	var emitted []intent.Intent
	if err := NewAI(sc.reactorID).React(reactCtx(&emitted, nil), sc.turn(), sc.leave); err != nil {
		t.Fatalf("React: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("want one reaction, got %v", emitted)
	}
	ri := emitted[0].(intent.IntentReact)
	if ri.FeatureInstanceID != oaID || ri.ReactorActorID != sc.reactorID || ri.Event != events.Event(sc.leave) {
		t.Errorf("want Opportunity Attack by the reactor for the move, got %+v", ri)
	}
}

// TestAIController_React_SpellClassAndSlot: the AI casts a reaction spell as
// the class it's prepared in, at the lowest slot it has left at or above the
// spell's level.
func TestAIController_React_SpellClassAndSlot(t *testing.T) {
	spell := newOptionStub("test.option.spell", types.TriggerHitByAttack)
	spell.spec.Spell = testSpellReaction
	wizard := dummies.Actor().Class(types.ClassWizard, 1).
		PreparedSpells(types.ClassWizard, testSpellReaction).
		SpellSlots([10]int{1: 0, 2: 1})
	sc := newOptionsScene(t, wizard, spell)
	hit := events.Attack{AttackerID: sc.moverID, DefenderID: sc.reactorID, Roll: types.RollOutcome{Success: true}}

	var emitted []intent.Intent
	if err := NewAI(sc.reactorID).React(reactCtx(&emitted, nil), sc.turn(), hit); err != nil {
		t.Fatalf("React: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("want one reaction, got %v", emitted)
	}
	ri := emitted[0].(intent.IntentReact)
	if ri.FeatureInstanceID != spell.ID() || ri.ClassKey != types.ClassWizard || ri.SlotLevel != 2 {
		t.Errorf("want the spell as Wizard at slot 2, got %+v", ri)
	}
}

func TestLowestSlot(t *testing.T) {
	cases := []struct {
		name  string
		spell types.SpellKey
		slots [10]int
		want  int
	}{
		{"spell's own level", types.SpellShield, [10]int{1: 1, 2: 1}, 1},
		{"skips a spent level", types.SpellShield, [10]int{1: 0, 2: 0, 3: 1}, 3},
		{"no slot left", types.SpellShield, [10]int{}, 0},
		{"cantrip", types.SpellFireBolt, [10]int{1: 1}, 0},
		{"unknown spell", "test.no.such.spell", [10]int{1: 1}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fac, err := state.NewFactory(nil, nil, nil)
			if err != nil {
				t.Fatalf("NewFactory: %v", err)
			}
			a, err := dummies.Actor().SpellSlots(tc.slots).Build(fac)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if got := lowestSlot(a, tc.spell); got != tc.want {
				t.Errorf("lowestSlot = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestAIController_React_NothingAvailable(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor())
	sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction})

	var emitted []intent.Intent
	if err := NewAI(sc.reactorID).React(reactCtx(&emitted, nil), sc.turn(), sc.leave); err != nil {
		t.Fatalf("React: %v", err)
	}
	if len(emitted) != 0 {
		t.Errorf("want no reaction when none is available, got %v", emitted)
	}
}

func TestPlayerController_React_PromptsOnlyWhenAvailable(t *testing.T) {
	t.Run("nothing available", func(t *testing.T) {
		sc := newOptionsScene(t, dummies.Actor())
		sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction})
		c := NewPlayer(sc.reactorID, nil)
		prompted := false
		c.ReactionFunc = func([]types.FeatureOption) { prompted = true }
		var emitted []intent.Intent
		next := func() intent.Intent { t.Fatal("must not wait for input"); return nil }

		if err := c.React(reactCtx(&emitted, next), sc.turn(), sc.leave); err != nil {
			t.Fatalf("React: %v", err)
		}
		if prompted || len(emitted) != 0 {
			t.Errorf("want no prompt and no intent, got prompted=%v emitted=%v", prompted, emitted)
		}
	})
	t.Run("one available", func(t *testing.T) {
		refused := newOptionStub("test.option.refused", types.TriggerLeavesReach)
		refused.canErr = errors.New("refused")
		sc := newOptionsScene(t, dummies.Actor(), refused)
		c := NewPlayer(sc.reactorID, nil)
		var sent []types.FeatureOption
		c.ReactionFunc = func(opts []types.FeatureOption) { sent = opts }
		choice := intent.IntentReact{ReactorActorID: sc.reactorID}
		var emitted []intent.Intent

		if err := c.React(reactCtx(&emitted, func() intent.Intent { return choice }), sc.turn(), sc.leave); err != nil {
			t.Fatalf("React: %v", err)
		}
		if names := optionsByName(sent); len(names) != 2 || names["test.option.refused"].Available() {
			t.Errorf("want both reactions sent, the refused one unavailable, got %v", sent)
		}
		if len(emitted) != 1 || emitted[0] != intent.Intent(choice) {
			t.Errorf("want the player's choice emitted, got %v", emitted)
		}
	})
}

func TestPlayerController_Act_SendsActivationOptions(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	c := NewPlayer(sc.reactorID, nil)
	var sent []types.FeatureOption
	c.ActionsFunc = func(opts []types.FeatureOption) { sent = opts }
	var emitted []intent.Intent
	next := func() intent.Intent { return intent.IntentEndTurn{TargetActorID: sc.reactorID} }

	if err := c.Act(reactCtx(&emitted, next), sc.turn()); err != nil {
		t.Fatalf("Act: %v", err)
	}
	if _, ok := optionsByName(sent)["Rage"]; !ok {
		t.Errorf("want Rage among the activation options sent, got %v", sent)
	}
}
