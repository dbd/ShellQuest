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
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/trace"
)

// scriptedReaction answers trigger with result.
type scriptedReaction struct {
	testutil.StubFeature
	trigger types.ReactionTrigger
	result  hooks.ReactionResult
	reacted int
}

func newScriptedReaction(key types.FeatureKey, trigger types.ReactionTrigger, result hooks.ReactionResult) *scriptedReaction {
	return &scriptedReaction{
		StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: key},
		trigger:     trigger,
		result:      result,
	}
}

func (s *scriptedReaction) ReactionSpec() hooks.ReactionSpec {
	return hooks.ReactionSpec{FeatureInstanceID: s.FeatureID, Name: string(s.FeatureKey), Trigger: s.trigger}
}
func (s *scriptedReaction) CanReact(*hooks.ReactionCtx) error { return nil }
func (s *scriptedReaction) React(*hooks.ReactionCtx) (hooks.ReactionResult, error) {
	s.reacted++
	return s.result, nil
}

// opScene is a reactor Rhea at (1,1), a mover Mo at (2,1) in her reach, and
// Cy at (1,2), also in Mo's reach. Every d20 rolls a natural 20. The turn
// order is Rhea, Mo, Cy.
type opScene struct {
	g            *Game
	rhea, mo, cy types.ActorID
}

func newOpScene(t *testing.T, rheaFeats, moFeats []*scriptedReaction, moHP int) *opScene {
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

	build := func(name string, hp int, groups []types.GroupKey, feats []*scriptedReaction, pos types.Pos) types.ActorID {
		b := dummies.Actor().Name(name).HP(hp).Groups(groups...)
		for _, f := range feats {
			b.Feature(f)
		}
		a, err := b.Build(fac)
		if err != nil {
			t.Fatalf("Build %s: %v", name, err)
		}
		if err := st.AddActor(a); err != nil {
			t.Fatalf("AddActor %s: %v", name, err)
		}
		if err := st.World.PlaceActor(a.ID(), pos); err != nil {
			t.Fatalf("PlaceActor %s: %v", name, err)
		}
		g.AddController(a.ID(), controller.NewAI(a.ID()))
		return a.ID()
	}
	sc := &opScene{g: g}
	sc.rhea = build("Rhea", 20, playerGroups, rheaFeats, types.Pos{X: 1, Y: 1})
	sc.mo = build("Mo", moHP, enemyGroups, moFeats, types.Pos{X: 2, Y: 1})
	sc.cy = build("Cy", 20, playerGroups, nil, types.Pos{X: 1, Y: 2})
	g.StartCombat([]types.ActorID{sc.rhea, sc.mo, sc.cy})
	g.combat.order = []types.ActorID{sc.rhea, sc.mo, sc.cy}
	return sc
}

// moveAway is Mo's step to (3,1), out of Rhea's and Cy's reach.
func (sc *opScene) moveAway() intent.IntentMove {
	return intent.IntentMove{TargetActorID: sc.mo, TargetPos: types.Pos{X: 3, Y: 1}}
}

func (sc *opScene) featureID(t *testing.T, id types.ActorID, key types.FeatureKey) types.FeatureInstanceID {
	t.Helper()
	for _, f := range sc.g.state.Actors[id].Features() {
		if f.Type() == key {
			return f.ID()
		}
	}
	t.Fatalf("actor %d has no %v", id, key)
	return 0
}

// span is one operation span as the capture sink saw it open.
type span struct {
	name           string
	op             types.OperationID
	id, parentSpan uint64
}

// operationSpans returns the operation spans opened in c, in order.
func operationSpans(c *trace.CaptureSink) []span {
	var out []span
	for _, e := range c.Events {
		raw, ok := e.(*trace.EventRaw)
		if !ok || raw.Type() != trace.EventSpanStart {
			continue
		}
		op, ok := raw.Fields["op"].(types.OperationID)
		if !ok {
			continue
		}
		out = append(out, span{name: raw.Name, op: op, id: raw.SpanID(), parentSpan: raw.ParentSpanID()})
	}
	return out
}

func wantSpans(t *testing.T, got []span, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("want spans %v, got %+v", want, got)
	}
	for i, s := range got {
		if s.name != want[i] {
			t.Errorf("span %d: want %s, got %s", i, want[i], s.name)
		}
	}
}

func attacksOn(evts []events.Event, attacker, defender types.ActorID) int {
	n := 0
	for _, e := range evts {
		if a, ok := e.(events.Attack); ok && a.AttackerID == attacker && a.DefenderID == defender {
			n++
		}
	}
	return n
}

func indexOf[T events.Event](evts []events.Event) int {
	for i, e := range evts {
		if _, ok := e.(T); ok {
			return i
		}
	}
	return -1
}

// TestApply_ReactionNestsUnderItsOperation: Rhea's Opportunity Attack runs as
// a nested operation under Mo's move, and its attack as a follow-up nested
// under the reaction. Each gets its own operation ID.
func TestApply_ReactionNestsUnderItsOperation(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	oa := sc.featureID(t, sc.rhea, types.FeatureOpportunityAttack)
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		if _, ok := ev.(events.Move); ok && actorID == sc.rhea {
			return intent.IntentReact{ReactorActorID: sc.rhea, FeatureInstanceID: oa, Event: ev}, true
		}
		return nil, false
	}
	c := trace.NewCaptureSink()

	evts, err := sc.g.Apply(c, sc.moveAway())
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}

	spans := operationSpans(c)
	wantSpans(t, spans, []string{"IntentMove", "IntentReact", "IntentAttack", "IntentAttackRoll"})
	move, react, attack, roll := spans[0], spans[1], spans[2], spans[3]
	if move.parentSpan != 0 || react.parentSpan != move.id || attack.parentSpan != react.id || roll.parentSpan != attack.id {
		t.Errorf("want move → reaction → attack → attack roll, got %+v", spans)
	}
	if move.op == react.op || react.op == attack.op || move.op == attack.op || attack.op == roll.op {
		t.Errorf("want a distinct operation ID per Apply, got %+v", spans)
	}
	if attacksOn(evts, sc.rhea, sc.mo) != 1 {
		t.Fatalf("want Rhea's attack among the events applied, got %v", evts)
	}
	if indexOf[events.Move](evts) > indexOf[events.Attack](evts) {
		t.Errorf("want the move applied before the reaction's attack, got %v", evts)
	}
}

// TestApply_FollowUpsInOrder_NestedFinishesFirst: a reaction schedules two
// attacks. The first attack's own window, where Mo reacts, finishes before
// the second attack starts.
func TestApply_FollowUpsInOrder_NestedFinishesFirst(t *testing.T) {
	double := newScriptedReaction("test.react.double", types.TriggerLeavesReach, hooks.ReactionResult{})
	parry := newScriptedReaction("test.react.parry", types.TriggerHitByAttack, hooks.ReactionResult{})
	sc := newOpScene(t, []*scriptedReaction{double}, []*scriptedReaction{parry}, 20)
	double.result.Next = []intent.Intent{
		intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo},
		intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo},
	}

	var attacksSeen int
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		switch ev.(type) {
		case events.Move:
			if actorID == sc.rhea {
				return intent.IntentReact{ReactorActorID: sc.rhea, FeatureInstanceID: double.ID(), Event: ev}, true
			}
		case events.Attack:
			if actorID == sc.mo {
				attacksSeen++
				if attacksSeen == 1 {
					return intent.IntentReact{ReactorActorID: sc.mo, FeatureInstanceID: parry.ID(), Event: ev}, true
				}
			}
		}
		return nil, false
	}
	c := trace.NewCaptureSink()

	evts, err := sc.g.Apply(c, sc.moveAway())
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}

	spans := operationSpans(c)
	wantSpans(t, spans, []string{
		"IntentMove", "IntentReact",
		"IntentAttack", "IntentReact", "IntentAttackRoll",
		"IntentAttack", "IntentAttackRoll",
	})
	react, first, parried, firstRoll, second := spans[1], spans[2], spans[3], spans[4], spans[5]
	if first.parentSpan != react.id || second.parentSpan != react.id {
		t.Errorf("want both attacks nested under the reaction, got %+v", spans)
	}
	if parried.parentSpan != first.id || firstRoll.parentSpan != first.id {
		t.Errorf("want Mo's reaction, then the attack roll, nested under the first attack, got %+v", spans)
	}
	if parry.reacted != 1 {
		t.Errorf("want Mo's reaction run once, got %d", parry.reacted)
	}
	if n := attacksOn(evts, sc.rhea, sc.mo); n != 2 {
		t.Errorf("want both attacks applied, got %d", n)
	}
}

// TestApply_FailedFollowUpLeavesSiblings: the first scheduled attack fails;
// the second still runs and the operation succeeds.
func TestApply_FailedFollowUpLeavesSiblings(t *testing.T) {
	double := newScriptedReaction("test.react.double", types.TriggerLeavesReach, hooks.ReactionResult{})
	sc := newOpScene(t, []*scriptedReaction{double}, nil, 20)
	double.result.Next = []intent.Intent{
		intent.IntentAttack{AttackerID: sc.rhea, DefenderID: 9999},
		intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo},
	}
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		if _, ok := ev.(events.Move); ok && actorID == sc.rhea {
			return intent.IntentReact{ReactorActorID: sc.rhea, FeatureInstanceID: double.ID(), Event: ev}, true
		}
		return nil, false
	}

	evts, err := sc.g.Apply(trace.NopSink{}, sc.moveAway())
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if attacksOn(evts, sc.rhea, sc.mo) != 1 {
		t.Errorf("want the second attack applied after the first failed, got %v", evts)
	}
}

// TestApply_FailedReactionLeavesParent: Rhea's reaction is rejected; the move
// stays applied and Cy is still offered the event.
func TestApply_FailedReactionLeavesParent(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	var offeredCy bool
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		if _, ok := ev.(events.Move); !ok {
			return nil, false
		}
		switch actorID {
		case sc.rhea:
			return intent.IntentReact{ReactorActorID: sc.rhea, FeatureInstanceID: types.NewFeatureInstanceID(), Event: ev}, true
		case sc.cy:
			offeredCy = true
		}
		return nil, false
	}

	evts, err := sc.g.Apply(trace.NopSink{}, sc.moveAway())
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if indexOf[events.Move](evts) < 0 || sc.g.state.World.ActorPos[sc.mo] != (types.Pos{X: 3, Y: 1}) {
		t.Errorf("want the move applied despite the failed reaction, got %v", evts)
	}
	if !offeredCy {
		t.Error("want Cy offered the move after Rhea's reaction failed")
	}
}

// TestApply_FailedResolveAppliesNothing: a rejected intent applies no events
// and opens no window.
func TestApply_FailedResolveAppliesNothing(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	sc.g.react = func(trace.Sink, types.ActorID, events.Event) (intent.Intent, bool) {
		t.Error("no window may open for a failed resolve")
		return nil, false
	}
	budget := sc.g.state.Actors[sc.mo].TurnBudget()

	evts, err := sc.g.Apply(trace.NopSink{}, intent.IntentMove{TargetActorID: sc.mo, TargetPos: types.Pos{X: 5, Y: 5}})
	if err == nil {
		t.Fatal("want an error for a non-adjacent move")
	}
	if len(evts) != 0 {
		t.Errorf("want no events applied, got %v", evts)
	}
	if sc.g.state.Actors[sc.mo].TurnBudget() != budget || sc.g.state.World.ActorPos[sc.mo] != (types.Pos{X: 2, Y: 1}) {
		t.Error("a failed resolve changed state")
	}
}

// TestApply_ReducerFollowUpsBeforeWindow: Rhea's attack kills Mo. ActorDied,
// a reducer follow-up, is among the events applied, is applied before the
// damage's window opens, and opens no window of its own.
func TestApply_ReducerFollowUpsBeforeWindow(t *testing.T) {
	sc := newOpScene(t, nil, nil, 1)
	var deadAtDamageWindow, diedOffered bool
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		switch ev.(type) {
		case events.DealDamage:
			deadAtDamageWindow = sc.g.state.Actors[sc.mo].IsDead()
		case events.ActorDied:
			diedOffered = true
		}
		return nil, false
	}

	evts, err := sc.g.Apply(trace.NopSink{}, intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo, Cost: []types.ActionCost{types.CostAction, types.CostAttack}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if indexOf[events.ActorDied](evts) < 0 {
		t.Fatalf("want ActorDied among the events applied, got %v", evts)
	}
	if !deadAtDamageWindow {
		t.Error("want ActorDied applied before the damage's window opens")
	}
	if diedOffered {
		t.Error("a reducer follow-up must not open a window")
	}
}

// TestAdvanceTurn_StartsTurnAsOperation: the next actor's turn starts as its
// own operation, which resets their budget and offers TurnStarted to every
// actor.
func TestAdvanceTurn_StartsTurnAsOperation(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	sc.g.ApplyEvents(events.TurnBudgetSpent{ActorID: sc.mo, Cost: types.CostBonusAction})
	var offered []types.ActorID
	sc.g.react = func(_ trace.Sink, actorID types.ActorID, ev events.Event) (intent.Intent, bool) {
		if ts, ok := ev.(events.TurnStarted); ok && ts.ActorID == sc.mo {
			offered = append(offered, actorID)
		}
		return nil, false
	}
	sc.g.capture.Reset()

	if err := sc.g.AdvanceTurn(); err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}

	if sc.g.CurrentActor() != sc.mo {
		t.Fatalf("current actor = %d, want Mo %d", sc.g.CurrentActor(), sc.mo)
	}
	wantSpans(t, operationSpans(sc.g.capture), []string{"IntentStartTurn"})
	if sc.g.state.Actors[sc.mo].TurnBudget().BonusActionUsed {
		t.Error("want Mo's budget reset when his turn starts")
	}
	if len(offered) != 3 {
		t.Errorf("want TurnStarted offered to all 3 actors, got %v", offered)
	}
}

// TestStartCombat_StartsFirstTurnAsOperation: the first combat turn starts
// through Apply like any other.
func TestStartCombat_StartsFirstTurnAsOperation(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	sc.g.capture.Reset()

	sc.g.StartCombat([]types.ActorID{sc.rhea, sc.mo, sc.cy})

	wantSpans(t, operationSpans(sc.g.capture), []string{"IntentStartTurn"})
}

// TestRunCombatTurn_StartTurnFromController_Dropped: only game starts turns.
// Rhea sends a start of her own turn mid-turn; it is dropped, so the budget
// she spent stays spent.
func TestRunCombatTurn_StartTurnFromController_Dropped(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	sc.g.controllers[sc.rhea] = controller.NewPlayer(sc.rhea, nil)
	sc.g.ApplyEvents(events.TurnBudgetSpent{ActorID: sc.rhea, Cost: types.CostBonusAction})
	s, _, evts := newTestServer(sc.g)
	s.events = evts
	s.playerInputs[sc.rhea] = make(chan intent.Intent, 2)
	s.playerInputs[sc.rhea] <- intent.IntentStartTurn{ActorID: sc.rhea, TurnNumber: 1}
	s.playerInputs[sc.rhea] <- intent.IntentEndTurn{TargetActorID: sc.rhea}

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn: %v", err)
	}
	if !sc.g.state.Actors[sc.rhea].TurnBudget().BonusActionUsed {
		t.Error("a controller's IntentStartTurn was applied: Rhea's budget was reset")
	}
	if sc.g.CurrentActor() != sc.mo {
		t.Errorf("want the turn ended by the end-turn intent that followed, current actor %d", sc.g.CurrentActor())
	}
}

// TestApply_ReactionUsedInNestedWindow_NotOfferedAgain runs real AI
// controllers. Mo attacks Rhea; Rhea answers the Attack with a counter-attack
// that spends her reaction. When the damage's window opens later in the same
// operation, her damage reaction is unavailable, so she doesn't react again.
func TestApply_ReactionUsedInNestedWindow_NotOfferedAgain(t *testing.T) {
	counter := newScriptedReaction("test.react.counter", types.TriggerHitByAttack, hooks.ReactionResult{})
	rebuke := newScriptedReaction("test.react.rebuke", types.TriggerTookDamage, hooks.ReactionResult{})
	sc := newOpScene(t, []*scriptedReaction{counter, rebuke}, nil, 20)
	counter.result.Next = []intent.Intent{intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo}}
	newTestServer(sc.g)

	evts, err := sc.g.Apply(trace.NopSink{}, intent.IntentAttack{AttackerID: sc.mo, DefenderID: sc.rhea, Cost: []types.ActionCost{types.CostAction, types.CostAttack}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if counter.reacted != 1 || attacksOn(evts, sc.rhea, sc.mo) != 1 {
		t.Fatalf("want Rhea's counter-attack, got reacted=%d events %v", counter.reacted, evts)
	}
	if indexOf[events.DealDamage](evts) < 0 {
		t.Fatalf("want Mo's attack to deal damage, got %v", evts)
	}
	if rebuke.reacted != 0 {
		t.Error("Rhea reacted again after spending her reaction in a nested window")
	}
}
