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
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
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

func (s *scriptedReaction) ReactionSpecs(*hooks.ReactionCtx) []hooks.ReactionSpec {
	return []hooks.ReactionSpec{{FeatureInstanceID: s.FeatureID, Name: string(s.FeatureKey), Trigger: s.trigger}}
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
	st, err := fac.NewState(state.StateConfig{World: TestWorld.NewDungeon()})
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
