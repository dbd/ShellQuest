package resolve

import (
	"reflect"
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

const testSpellReaction types.SpellKey = "test.spell.reaction"

func init() {
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:   testSpellReaction,
		Level: 1,
		Cost:  types.CostReaction,
	})
}

// stubReaction is a local test-only implementation of hooks.Reaction. It
// answers TriggerLeavesReach unless its spec says otherwise.
type stubReaction struct {
	testutil.StubFeature
	spec    hooks.ReactionSpec
	canErr  error
	result  hooks.ReactionResult
	err     error
	reacted bool
}

func (s *stubReaction) ReactionSpec() hooks.ReactionSpec { return s.spec }
func (s *stubReaction) CanReact(_ *hooks.ReactionCtx) error {
	return s.canErr
}
func (s *stubReaction) React(_ *hooks.ReactionCtx) (hooks.ReactionResult, error) {
	s.reacted = true
	return s.result, s.err
}

func newStubReaction(key types.FeatureKey) *stubReaction {
	id := types.NewFeatureInstanceID()
	return &stubReaction{
		StubFeature: testutil.StubFeature{FeatureID: id, FeatureKey: key},
		spec:        hooks.ReactionSpec{FeatureInstanceID: id, Name: string(key), Trigger: types.TriggerLeavesReach},
	}
}

// reactState places a reactor (with optional extra features) and an initiator.
// Both are real actors, so the reactor also has Opportunity Attack. A nil pos
// leaves that actor out of the world.
func reactState(t *testing.T, reactorPos, initiatorPos *types.Pos, feats ...*stubReaction) (*state.State, Ctx, types.ActorID, types.ActorID) {
	t.Helper()
	return reactStateWith(t, dummies.Actor(), reactorPos, initiatorPos, feats...)
}

// reactStateWith is reactState with the reactor built from b.
func reactStateWith(t *testing.T, b *dummies.ActorBuilder, reactorPos, initiatorPos *types.Pos, feats ...*stubReaction) (*state.State, Ctx, types.ActorID, types.ActorID) {
	t.Helper()
	fac, s := newTestState(t)
	b = b.HP(20).Stats(types.Stats{Str: 10, Dex: 10})
	for _, f := range feats {
		b.Feature(f)
	}
	reactor, err := b.Build(fac)
	if err != nil {
		t.Fatalf("Build reactor: %v", err)
	}
	initiator, err := dummies.Actor().HP(20).Stats(types.Stats{Str: 10, Dex: 10}).Build(fac)
	if err != nil {
		t.Fatalf("Build initiator: %v", err)
	}
	for _, p := range []struct {
		a   *state.Actor
		pos *types.Pos
	}{{reactor, reactorPos}, {initiator, initiatorPos}} {
		if err := s.AddActor(p.a); err != nil {
			t.Fatalf("AddActor: %v", err)
		}
		if p.pos != nil {
			if err := s.World.PlaceActor(p.a.ID(), *p.pos); err != nil {
				t.Fatalf("PlaceActor: %v", err)
			}
		}
	}
	return s, stateCtx(s, testutil.FixedRNGVal{Val: 20}), reactor.ID(), initiator.ID()
}

func pos(x, y int) *types.Pos { return &types.Pos{X: x, Y: y} }

// Positions for an Opportunity Attack: the initiator moves from (2,1), adjacent
// to the reactor at (1,1), to (3,1), out of reach.
var (
	oaReactorPos   = pos(1, 1)
	oaInitiatorPos = pos(3, 1)
	oaFromPos      = types.Pos{X: 2, Y: 1}
)

// leaveReach is the initiator's move out of the reactor's reach.
func leaveReach(initiatorID types.ActorID) events.Move {
	return events.Move{TargetActorID: initiatorID, FromPos: oaFromPos, TargetPos: *oaInitiatorPos}
}

// oaIntent is the reactor's Opportunity Attack against the initiator leaving
// its reach.
func oaIntent(t *testing.T, s *state.State, reactorID, initiatorID types.ActorID) intent.IntentReact {
	t.Helper()
	return intent.IntentReact{
		ReactorActorID:    reactorID,
		FeatureInstanceID: featureID(t, s.Actors[reactorID], types.FeatureOpportunityAttack),
		Event:             leaveReach(initiatorID),
	}
}

// stubIntent selects stub as the reactor's reaction to the initiator leaving
// its reach.
func stubIntent(stub *stubReaction, reactorID, initiatorID types.ActorID) intent.IntentReact {
	return intent.IntentReact{
		ReactorActorID:    reactorID,
		FeatureInstanceID: stub.ID(),
		Event:             leaveReach(initiatorID),
	}
}

func disengage(t *testing.T, s *state.State, id types.ActorID) {
	t.Helper()
	applyEvents(s, []events.Event{events.ApplyEffect{TargetID: id, EffectType: types.EffectDisengaged, Duration: types.DurationIndefinite}})
	if !s.Actors[id].HasEffect(types.EffectDisengaged) {
		t.Fatalf("actor %d: Disengaged was not applied", id)
	}
}

func wantReject(t *testing.T, err error, reason string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want an error containing %q, got nil", reason)
	}
	if !strings.Contains(err.Error(), reason) {
		t.Errorf("want an error containing %q, got %v", reason, err)
	}
}

func TestResolveReactIntent_ReactorNotFound(t *testing.T) {
	_, s := newTestState(t)
	_, err := ResolveReactIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentReact{
		ReactorActorID: 1,
		Event:          leaveReach(2),
	})
	if err == nil {
		t.Error("expected error when reactor not found")
	}
}

func TestResolveReactIntent_InitiatorNotFound(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)
	i := oaIntent(t, s, reactorID, initiatorID)
	i.Event = leaveReach(initiatorID + 1000)
	if _, err := ResolveReactIntent(ctx, i); err == nil {
		t.Error("expected error when initiator not found")
	}
}

func TestResolveReactIntent_ReactorPosNotFound(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, nil, oaInitiatorPos)
	if _, err := ResolveReactIntent(ctx, oaIntent(t, s, reactorID, initiatorID)); err == nil {
		t.Error("expected error when reactor position not found")
	}
}

func TestResolveReactIntent_InitiatorPosNotFound(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, nil)
	if _, err := ResolveReactIntent(ctx, oaIntent(t, s, reactorID, initiatorID)); err == nil {
		t.Error("expected error when initiator position not found")
	}
}

func TestResolveReactIntent_EventOpensNoWindow(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)
	i := oaIntent(t, s, reactorID, initiatorID)
	i.Event = events.TurnEnded{}
	wantReject(t, func() error { _, err := ResolveReactIntent(ctx, i); return err }(), "opens no reaction window")
}

func TestResolveReactIntent_UnknownFeature(t *testing.T) {
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)
	_, err := ResolveReactIntent(ctx, intent.IntentReact{
		ReactorActorID:    reactorID,
		FeatureInstanceID: types.NewFeatureInstanceID(),
		Event:             leaveReach(initiatorID),
	})
	wantReject(t, err, "not found")
}

// schedulesAttack reports whether res spends attacker's reaction and
// schedules exactly one attack, with no cost, from attacker on defender.
func schedulesAttack(res Result, attacker, defender types.ActorID) bool {
	return spendsReaction(res, attacker) &&
		reflect.DeepEqual(res.Next, []intent.Intent{intent.IntentAttack{AttackerID: attacker, DefenderID: defender}})
}

// spendsReaction reports whether res's only event spends reactor's reaction.
func spendsReaction(res Result, reactor types.ActorID) bool {
	return len(res.Events) == 1 && res.Events[0] == events.TurnBudgetSpent{ActorID: reactor, Cost: types.CostReaction}
}

// TestResolveReactIntent_OpportunityAttack verifies the reactor's real
// Opportunity Attack schedules its attack as a follow-up, and that driving it
// attacks with the reaction.
func TestResolveReactIntent_OpportunityAttack(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)

	res, err := ResolveReactIntent(ctx, oaIntent(t, s, reactorID, initiatorID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !schedulesAttack(res, reactorID, initiatorID) {
		t.Fatalf("want the reaction spent and one granted attack on the initiator, got %+v", res)
	}

	evts, err := drive(s, ctx, oaIntent(t, s, reactorID, initiatorID), nil)
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	var attacked bool
	var spent []events.TurnBudgetSpent
	for _, e := range evts {
		switch ev := e.(type) {
		case events.Attack:
			attacked = ev.AttackerID == reactorID && ev.DefenderID == initiatorID
		case events.TurnBudgetSpent:
			spent = append(spent, ev)
		}
	}
	if !attacked {
		t.Errorf("want an Attack from the reactor on the initiator, got %v", evts)
	}
	if want := (events.TurnBudgetSpent{ActorID: reactorID, Cost: types.CostReaction}); len(spent) != 1 || spent[0] != want {
		t.Errorf("want only the reaction spent, once, got %v", spent)
	}
}

// TestResolveReactIntent_OpportunityAttack_AfterAttackAction: a reactor who
// has used their action and attack this turn can still make an Opportunity
// Attack, and it spends only the reaction.
func TestResolveReactIntent_OpportunityAttack_AfterAttackAction(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)
	applyEvents(s, []events.Event{
		events.TurnBudgetSpent{ActorID: reactorID, Cost: types.CostAction},
		events.TurnBudgetSpent{ActorID: reactorID, Cost: types.CostAttack},
	})

	evts, err := drive(s, ctx, oaIntent(t, s, reactorID, initiatorID), nil)
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if indexOfType[events.Attack](evts) < 0 {
		t.Fatalf("want the Opportunity Attack made, got %v", evts)
	}
	budget := s.Actors[reactorID].TurnBudget()
	if !budget.ReactionUsed || budget.ActionsUsed != 1 || budget.AttacksUsed != 1 {
		t.Errorf("want only the reaction spent, got %+v", budget)
	}
}

// TestResolveReactIntent_OpportunityAttack_StaysInReach verifies a move that
// stays in reach doesn't trigger Opportunity Attack.
func TestResolveReactIntent_OpportunityAttack_StaysInReach(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, pos(1, 1), pos(2, 1))
	i := oaIntent(t, s, reactorID, initiatorID)
	i.Event = events.Move{TargetActorID: initiatorID, FromPos: types.Pos{X: 2, Y: 2}, TargetPos: types.Pos{X: 2, Y: 1}}

	_, err := ResolveReactIntent(ctx, i)
	wantReject(t, err, "doesn't answer this event")
}

func TestResolveReactIntent_DisengagedMover_NoOpportunityAttack(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)
	disengage(t, s, initiatorID)

	_, err := ResolveReactIntent(ctx, oaIntent(t, s, reactorID, initiatorID))
	wantReject(t, err, "doesn't answer this event")
}

func TestResolveReactIntent_DisengagedReactor_StillAttacks(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)
	disengage(t, s, reactorID)

	res, err := ResolveReactIntent(ctx, oaIntent(t, s, reactorID, initiatorID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !schedulesAttack(res, reactorID, initiatorID) {
		t.Errorf("want an attack from a disengaged reactor, got %+v", res)
	}
}

func TestResolveReactIntent_ReactionUsed_Rejected(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactStateWith(t,
		dummies.Actor().Budget(types.TurnBudget{ReactionUsed: true}),
		oaReactorPos, oaInitiatorPos)

	_, err := ResolveReactIntent(ctx, oaIntent(t, s, reactorID, initiatorID))
	wantReject(t, err, "reaction already used")
}

// TestResolveReactIntent_DeadReactor_Rejected: a reactor at 0 hit points
// can't react, even if a controller sends the reaction anyway.
func TestResolveReactIntent_DeadReactor_Rejected(t *testing.T) {
	s, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos)
	i := oaIntent(t, s, reactorID, initiatorID)
	applyEvents(s, []events.Event{events.DealDamage{AttackerID: initiatorID, DefenderID: reactorID, Amount: 1000}})

	_, err := ResolveReactIntent(ctx, i)
	wantReject(t, err, "can't act at 0 hit points")
}

func TestResolveReactIntent_TriggerMismatch_Rejected(t *testing.T) {
	stub := newStubReaction("test.react.trigger")
	stub.spec.Trigger = types.TriggerHitByAttack
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos, stub)

	_, err := ResolveReactIntent(ctx, stubIntent(stub, reactorID, initiatorID))
	wantReject(t, err, "doesn't answer this event")
	if stub.reacted {
		t.Error("a mismatched reaction must not run")
	}
}

func TestResolveReactIntent_NoSpellSlot_Rejected(t *testing.T) {
	stub := newStubReaction("test.react.spell")
	stub.spec.Spell = testSpellReaction
	wizard := dummies.Actor().Class(types.ClassWizard, 1).PreparedSpells(types.ClassWizard, testSpellReaction)
	_, ctx, reactorID, initiatorID := reactStateWith(t, wizard, oaReactorPos, oaInitiatorPos, stub)

	_, err := ResolveReactIntent(ctx, stubIntent(stub, reactorID, initiatorID))
	wantReject(t, err, "no spell slot of level 1 or higher")
	if stub.reacted {
		t.Error("a reaction without a slot must not run")
	}
}

func TestResolveReactIntent_CanReactRefuses_Rejected(t *testing.T) {
	stub := newStubReaction("test.react.refuse")
	stub.canErr = errHook
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos, stub)

	_, err := ResolveReactIntent(ctx, stubIntent(stub, reactorID, initiatorID))
	wantHookErr(t, err)
	if stub.reacted {
		t.Error("a refused reaction must not run")
	}
}

// TestResolveReactIntent_OnlySelectedRuns verifies only the selected reaction
// runs: neither the other stub nor the reactor's Opportunity Attack fires.
func TestResolveReactIntent_OnlySelectedRuns(t *testing.T) {
	selected := newStubReaction("test.react.selected")
	other := newStubReaction("test.react.other")
	other.err = errHook
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos, selected, other)

	res, err := ResolveReactIntent(ctx, stubIntent(selected, reactorID, initiatorID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !selected.reacted {
		t.Error("the selected reaction did not run")
	}
	if other.reacted {
		t.Error("an unselected reaction ran")
	}
	if !spendsReaction(res, reactorID) || len(res.Next) != 0 {
		t.Errorf("want only the reaction spent by a reaction with an empty result, got %+v", res)
	}
}

func TestResolveReactIntent_HookReturnsError(t *testing.T) {
	stub := newStubReaction("test.react.error")
	stub.err = errHook
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos, stub)

	_, err := ResolveReactIntent(ctx, stubIntent(stub, reactorID, initiatorID))
	wantHookErr(t, err)
}

func TestResolveReactIntent_Negate(t *testing.T) {
	stub := newStubReaction("test.react.negate")
	stub.result = hooks.ReactionResult{Negate: true, NegateReason: "shield"}
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos, stub)

	evts, err := eventsOf(ResolveReactIntent(ctx, stubIntent(stub, reactorID, initiatorID)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var negated bool
	for _, e := range evts {
		if _, ok := e.(events.Negate); ok {
			negated = true
		}
	}
	if !negated {
		t.Errorf("expected a Negate event, got %v", evts)
	}
}

// TestResolveReactIntent_HookCancels verifies a cancelling hook adds nothing.
func TestResolveReactIntent_HookCancels(t *testing.T) {
	stub := newStubReaction("test.react.cancel")
	stub.result = hooks.ReactionResult{Cancel: true}
	_, ctx, reactorID, initiatorID := reactState(t, oaReactorPos, oaInitiatorPos, stub)

	res, err := ResolveReactIntent(ctx, stubIntent(stub, reactorID, initiatorID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Events) != 0 || len(res.Next) != 0 {
		t.Errorf("want an empty result when the hook cancels, got %+v", res)
	}
}
