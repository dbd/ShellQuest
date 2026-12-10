package controller

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/testutil/fixtures"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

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

func (s *optionStub) ReactionSpecs(*hooks.ReactionCtx) []hooks.ReactionSpec {
	return []hooks.ReactionSpec{s.spec}
}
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
	s, err := fac.NewState(state.StateConfig{Area: TestWorld.NewDungeon()})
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
		if err := s.Area.PlaceActor(p.a.ID(), p.pos); err != nil {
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

func optionsByName(opts []types.ControllerOption) map[string]types.ControllerOption {
	m := map[string]types.ControllerOption{}
	for _, o := range opts {
		m[o.Name] = o
	}
	return m
}

// TestReactionOptions: an event with no window lists nothing. In a window, a
// reaction whose trigger doesn't match, or whose spell isn't prepared, is left
// out; an eligibility error becomes the option's reason; a spell's option
// names the classes it's prepared in.
func TestReactionOptions(t *testing.T) {
	hit := newOptionStub("test.option.hit", types.TriggerHitByAttack)
	refused := newOptionStub("test.option.refused", types.TriggerLeavesReach)
	refused.canErr = errors.New("refused")
	prepared := newOptionStub("test.option.prepared", types.TriggerLeavesReach)
	prepared.spec.Spell = types.SpellShield
	unprepared := newOptionStub("test.option.unprepared", types.TriggerLeavesReach)
	unprepared.spec.Spell = types.SpellMagicMissile
	wizard := dummies.Actor().Class(types.ClassWizard, 1).PreparedSpells(types.ClassWizard, types.SpellShield)
	sc := newOptionsScene(t, wizard, hit, refused, prepared, unprepared)

	if opts := ReactionOptions(sc.turn(), events.TurnEnded{}); opts != nil {
		t.Errorf("an event with no window lists nothing, got %v", opts)
	}
	opts := optionsByName(ReactionOptions(sc.turn(), sc.leave))
	if _, ok := opts["test.option.hit"]; ok {
		t.Error("a reaction whose trigger doesn't match must be left out")
	}
	if _, ok := opts["test.option.unprepared"]; ok {
		t.Error("a reaction spell that isn't prepared must be left out")
	}
	if got := opts["test.option.refused"].Unavailable; got != "refused" {
		t.Errorf("want the CanReact error as the reason, got %q", got)
	}
	if got := opts["test.option.prepared"].Class; got != types.ClassWizard {
		t.Errorf("want the spell's option to name the class it's prepared in, got %v", got)
	}
	for _, o := range opts {
		if o.Kind != types.OptionReact {
			t.Errorf("%s: want Kind OptionReact, got %d", o.Name, o.Kind)
		}
	}
	listed := ReactionOptions(sc.turn(), sc.leave)
	for i, o := range listed {
		if want := types.OptionID(i + 1); o.ID != want {
			t.Errorf("option %d (%s): want OptionID %d, got %d", i, o.Name, want, o.ID)
		}
	}
}

// TestActivationOptions: an eligibility error becomes the option's reason.
func TestActivationOptions(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostBonusAction})
	if got := optionsByName(Options(sc.turn()))["Rage"].Unavailable; got != "bonus action already used this turn" {
		t.Errorf("want Rage listed with the bonus-action reason, got %q", got)
	}
}

// TestOptions_EndTurn: ending the turn is always listed and available, even
// with the action, bonus action and movement spent.
func TestOptions_EndTurn(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor())
	sc.apply(
		events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostAction, Action: types.ActionAttack},
		events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostBonusAction},
	)
	var got []types.ControllerOption
	for _, o := range Options(sc.turn()) {
		if o.Kind == types.OptionEndTurn {
			got = append(got, o)
		}
	}
	if len(got) != 1 || !got[0].Available() || got[0].Cost != types.CostFree {
		t.Errorf("want one available, free end turn option, got %+v", got)
	}
}

// attackCover covers attacks for free.
type attackCover struct{ testutil.StubFeature }

func (attackCover) Use(*hooks.UseCtx)      {}
func (attackCover) Cost() types.ActionCost { return types.CostFree }
func (attackCover) ModifyActionUsage(_ *hooks.TurnCtx, a types.ActionType) bool {
	return a == types.ActionAttack
}

// TestOptions_AttackCover: with the action spent, the attack option is
// unavailable; with a feature covering the attack, it is available and free.
func TestOptions_AttackCover(t *testing.T) {
	spent := events.TurnBudgetSpent{Cost: types.CostAction, Action: types.ActionAttack}
	attack := func(sc *optionsScene) types.ControllerOption {
		for _, o := range Options(sc.turn()) {
			if o.Kind == types.OptionAttack {
				return o
			}
		}
		t.Fatal("no attack option")
		return types.ControllerOption{}
	}

	plain := newOptionsScene(t, dummies.Actor())
	spent.ActorID = plain.reactorID
	plain.apply(spent)
	if o := attack(plain); o.Available() {
		t.Errorf("action spent, no cover: want the attack unavailable, got %+v", o)
	}

	cover := &attackCover{testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.option.cover"}}
	covered := newOptionsScene(t, dummies.Actor().Feature(cover))
	spent.ActorID = covered.reactorID
	covered.apply(spent)
	if o := attack(covered); !o.Available() || o.Cost != types.CostFree {
		t.Errorf("action spent, with a cover: want an available, free attack, got %+v", o)
	}
}

// TestOptions_Equipment: an equipable item carried but not equipped has an
// equip option naming it; once equipped it has an unequip option instead.
func TestOptions_Equipment(t *testing.T) {
	dagger, err := items.NewWeapon(*fixtures.TemplateDagger())
	if err != nil {
		t.Fatalf("NewWeapon: %v", err)
	}
	sc := newOptionsScene(t, dummies.Actor().Inventory(dagger))
	daggerOption := func() (types.ControllerOption, int) {
		var found types.ControllerOption
		n := 0
		for _, o := range Options(sc.turn()) {
			if o.Item == dagger.ID() {
				found = o
				n++
			}
		}
		return found, n
	}

	if o, n := daggerOption(); n != 1 || o.Kind != types.OptionEquip || !o.Available() {
		t.Fatalf("want one equip option for the carried dagger, got %d: %+v", n, o)
	}
	item := sc.s.Actors[sc.reactorID].Inventory().GetItem(dagger.ID())
	sc.apply(events.EquipItem{TargetID: sc.reactorID, Item: item})
	if o, n := daggerOption(); n != 1 || o.Kind != types.OptionUnequip {
		t.Errorf("want one unequip option for the equipped dagger, got %d: %+v", n, o)
	}
}

const testHitSpell types.SpellKey = "test.reaction.hit"
const testDamageSpell types.SpellKey = "test.reaction.damage"

func init() {
	for _, entry := range []struct {
		key     types.SpellKey
		trigger types.ReactionTrigger
	}{
		{testHitSpell, types.TriggerHitByAttack}, {testDamageSpell, types.TriggerTookDamage},
	} {
		spec := fixtures.Shield()
		spec.Key, spec.Name, spec.ReactionTrigger = entry.key, string(entry.key), entry.trigger
		registry.GlobalRegistry.Spells.MustRegister(spec)
	}
}

func TestReactionOptions_OneFeatureMultipleSpells(t *testing.T) {
	b := dummies.Actor().Class(types.ClassWizard, 1).
		PreparedSpells(types.ClassWizard, testDamageSpell, testHitSpell, types.SpellShield, types.SpellShield, types.SpellFireBolt).
		SpellSlots([10]int{1: 1})
	sc := newOptionsScene(t, b)
	actor := sc.s.Actors[sc.reactorID]
	count := 0
	var featureID types.FeatureInstanceID
	for _, h := range actor.Hooks() {
		if f, ok := h.(interface{ Type() types.FeatureKey }); ok && f.Type() == types.FeatureSpellReaction {
			count++
			featureID = h.ID()
		}
	}
	if count != 1 {
		t.Fatalf("got %d spell-reaction features", count)
	}
	hit := events.Attack{AttackerID: sc.moverID, DefenderID: sc.reactorID, Roll: types.RollOutcome{Success: true}}
	opts := ReactionOptions(sc.turn(), hit)
	// Shield is prepared twice, so it is listed once per prepared entry.
	want := []types.SpellKey{types.SpellShield, types.SpellShield, testHitSpell}
	if len(opts) != len(want) {
		t.Fatalf("want Shield twice and the synthetic hit spell, got %+v", opts)
	}
	for i, key := range want {
		opt := opts[i]
		if opt.FeatureID != featureID || opt.Spell != key || !opt.Available() || opt.Class != types.ClassWizard {
			t.Errorf("choice %d: %+v", i, opt)
		}
	}
	damage := events.DealDamage{AttackerID: sc.moverID, DefenderID: sc.reactorID}
	if opts := ReactionOptions(sc.turn(), damage); len(opts) != 1 || opts[0].Spell != testDamageSpell || opts[0].FeatureID != featureID {
		t.Errorf("damage window: %+v", opts)
	}
	sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction})
	for _, opt := range ReactionOptions(sc.turn(), hit) {
		if opt.Available() {
			t.Errorf("spent reaction offered as available: %+v", opt)
		}
	}
}
