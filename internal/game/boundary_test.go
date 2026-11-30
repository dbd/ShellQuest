package game

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// stubController emits a fixed intent from Act and from React.
type stubController struct {
	id         types.ActorID
	act, react intent.Intent
}

func (c *stubController) ID() types.ActorID { return c.id }
func (c *stubController) Act(ctx controller.ControllerCtx, _ controller.TurnCtx) error {
	ctx.Emit(c.act)
	return nil
}
func (c *stubController) React(ctx controller.ControllerCtx, _ controller.TurnCtx, _ events.Event) error {
	ctx.Emit(c.react)
	return nil
}
func (c *stubController) Prompt(*types.PromptCtx) {}
func (c *stubController) IsPlayer() bool          { return false }

// TestAct_RejectsNonControllerIntents: in an action wait, only a controller
// intent is applied. Turn starts, reactions, internal stages and an attack
// that isn't paid for are refused.
func TestAct_RejectsNonControllerIntents(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	cases := map[string]intent.Intent{
		"start turn":   intent.IntentStartTurn{ActorID: sc.rhea, TurnNumber: 1},
		"react":        intent.IntentReact{ReactorActorID: sc.rhea},
		"no cost":      intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo},
		"free":         intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo, Cost: []types.ActionCost{types.CostAction, types.CostFree}},
		"spell attack": intent.IntentSpellAttack{CasterID: sc.rhea, TargetID: sc.mo, SpellKey: types.SpellFireBolt, ClassKey: types.ClassWizard},
		"attack roll":  intent.IntentAttackRoll{AttackerID: sc.rhea, DefenderID: sc.mo, Roll: types.RollOutcome{Natural20: true}, Damage: intent.DamageSpec{Base: 5}},
	}
	s, _, _ := newTestServer(sc.g)
	for name, i := range cases {
		evts, err := s.act(trace.NopSink{}, &stubController{id: sc.rhea, act: i}, sc.rhea)
		if err != nil || len(evts) != 0 {
			t.Errorf("%s: want refused, got %v, %v", name, evts, err)
		}
	}
	if hp := sc.g.state.Actors[sc.mo].HP(); hp != 20 {
		t.Errorf("want Mo untouched, HP %d", hp)
	}
	// The same attack roll, as a follow-up, does land: the refusal is the
	// boundary, not the intent.
	if evts, _ := sc.g.Apply(trace.NopSink{}, cases["attack roll"]); indexOf[events.DealDamage](evts) < 0 {
		t.Errorf("want the attack roll applied from inside the domain, got %v", evts)
	}
}

// TestAct_PinsActor: a controller intent naming another actor acts as the
// actor whose turn it is.
func TestAct_PinsActor(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	s, _, _ := newTestServer(sc.g)
	ctrl := &stubController{id: sc.rhea, act: intent.IntentAttack{AttackerID: sc.cy, DefenderID: sc.mo, Cost: []types.ActionCost{types.CostAction, types.CostAttack}}}

	evts, err := s.act(trace.NopSink{}, ctrl, sc.rhea)
	if err != nil {
		t.Fatalf("act: %v", err)
	}
	if attacksOn(evts, sc.rhea, sc.mo) != 1 || attacksOn(evts, sc.cy, sc.mo) != 0 {
		t.Errorf("want the attack made by Rhea, got %v", evts)
	}
}

// TestReact_RejectsNonReactionIntents: in a reaction wait, anything but a
// reaction is refused.
func TestReact_RejectsNonReactionIntents(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	s, _, _ := newTestServer(sc.g)
	ev := events.Move{TargetActorID: sc.mo, FromPos: types.Pos{X: 2, Y: 1}, TargetPos: types.Pos{X: 3, Y: 1}}
	for _, i := range []intent.Intent{
		intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo, Cost: []types.ActionCost{types.CostAction, types.CostAttack}},
		intent.IntentEndTurn{TargetActorID: sc.rhea},
		intent.IntentSpellAttack{CasterID: sc.rhea, TargetID: sc.mo},
		intent.IntentStartTurn{ActorID: sc.rhea},
	} {
		sc.g.controllers[sc.rhea] = &stubController{id: sc.rhea, react: i}
		if r, ok := s.react(trace.NopSink{}, sc.rhea, ev); ok {
			t.Errorf("%s: want refused in a reaction wait, got %+v", i.Name(), r)
		}
	}
}

// TestReact_PinsReactorAndEvent: a reaction naming another reactor or event
// is pinned to the actor being asked and the event that opened the window.
func TestReact_PinsReactorAndEvent(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	s, _, _ := newTestServer(sc.g)
	oa := sc.featureID(t, sc.rhea, types.FeatureOpportunityAttack)
	ev := events.Move{TargetActorID: sc.mo, FromPos: types.Pos{X: 2, Y: 1}, TargetPos: types.Pos{X: 3, Y: 1}}
	sc.g.controllers[sc.rhea] = &stubController{id: sc.rhea, react: intent.IntentReact{
		ReactorActorID: sc.cy, FeatureInstanceID: oa, Event: events.TurnEnded{ActorID: sc.cy},
	}}

	got, ok := s.react(trace.NopSink{}, sc.rhea, ev)
	want := intent.IntentReact{ReactorActorID: sc.rhea, FeatureInstanceID: oa, Event: ev}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("want %+v, got %+v (ok=%v)", want, got, ok)
	}
}
