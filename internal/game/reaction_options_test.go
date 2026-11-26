package game

import (
	"errors"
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

// optionStub is a reaction to TriggerLeavesReach whose CanReact returns canErr.
type optionStub struct {
	testutil.StubFeature
	canErr error
}

func newOptionStub(key types.FeatureKey, canErr error) *optionStub {
	return &optionStub{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: key}, canErr: canErr}
}

func (s *optionStub) ReactionSpec() hooks.ReactionSpec {
	return hooks.ReactionSpec{FeatureInstanceID: s.FeatureID, Name: string(s.FeatureKey), Trigger: types.TriggerLeavesReach}
}
func (s *optionStub) CanReact(*hooks.ReactionCtx) error { return s.canErr }
func (s *optionStub) React(*hooks.ReactionCtx) (hooks.ReactionResult, error) {
	return hooks.ReactionResult{}, nil
}

// reactionScene is a player reactor at (1,1), an AI mover that has just moved
// from (2,1), within the reactor's reach, to (3,1), out of it, and a second
// player Barbarian far away. The reactor has Opportunity Attack plus any extra
// features.
type reactionScene struct {
	s         *Server
	events    chan ServerEvent
	reactorID types.ActorID
	moverID   types.ActorID
	otherID   types.ActorID
	leave     events.Move
}

func newReactionScene(t *testing.T, feats ...*optionStub) *reactionScene {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	st, err := fac.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	g := NewGame(Config{RNG: rand.NewSeeded(1), Seed: 1, Sink: trace.NopSink{}}, st)

	rb := dummies.Actor().Name("Rhea").HP(20).Groups(playerGroups...)
	for _, f := range feats {
		rb.Feature(f)
	}
	r, err := rb.Build(fac)
	if err != nil {
		t.Fatalf("Build reactor: %v", err)
	}
	m, err := dummies.Actor().Name("Mo").HP(20).Groups(enemyGroups...).Build(fac)
	if err != nil {
		t.Fatalf("Build mover: %v", err)
	}
	o, err := dummies.Actor().Name("Pax").HP(20).Groups(playerGroups...).Class(types.ClassBarbarian, 1).Build(fac)
	if err != nil {
		t.Fatalf("Build other player: %v", err)
	}
	for _, p := range []struct {
		a   *state.Actor
		pos types.Pos
	}{{r, types.Pos{X: 1, Y: 1}}, {m, types.Pos{X: 2, Y: 1}}, {o, types.Pos{X: 9, Y: 9}}} {
		if err := st.AddActor(p.a); err != nil {
			t.Fatalf("AddActor: %v", err)
		}
		if err := st.World.PlaceActor(p.a.ID(), p.pos); err != nil {
			t.Fatalf("PlaceActor: %v", err)
		}
	}
	g.AddController(r.ID(), controller.NewPlayer(r.ID(), nil))
	g.AddController(m.ID(), controller.NewAI(m.ID()))
	g.AddController(o.ID(), controller.NewPlayer(o.ID(), nil))
	g.StartCombat([]types.ActorID{r.ID(), m.ID(), o.ID()})
	g.SetPlayerIDs([]types.ActorID{r.ID(), o.ID()})

	s, _, evts := newTestServer(g)
	s.events = evts
	for _, id := range []types.ActorID{r.ID(), o.ID()} {
		s.playerInputs[id] = make(chan intent.Intent, 4)
	}
	return &reactionScene{
		s: s, events: evts, reactorID: r.ID(), moverID: m.ID(), otherID: o.ID(),
		leave: events.Move{TargetActorID: m.ID(), FromPos: types.Pos{X: 2, Y: 1}, TargetPos: types.Pos{X: 3, Y: 1}},
	}
}

// moveAway applies the mover's step out of the reactor's reach as one
// operation, which opens the window, and returns every event applied.
func (sc *reactionScene) moveAway(t *testing.T) []events.Event {
	t.Helper()
	evts, err := sc.s.game.Apply(trace.NopSink{}, intent.IntentMove{TargetActorID: sc.moverID, TargetPos: sc.leave.TargetPos})
	if err != nil {
		t.Fatalf("Apply move: %v", err)
	}
	return evts
}

// input queues intents for actor id.
func (sc *reactionScene) input(id types.ActorID, is ...intent.Intent) {
	for _, i := range is {
		sc.s.playerInputs[id] <- i
	}
}

// drain returns every server event sent so far.
func (sc *reactionScene) drain() []ServerEvent {
	var out []ServerEvent
	for {
		select {
		case ev := <-sc.events:
			out = append(out, ev)
		default:
			return out
		}
	}
}

func (sc *reactionScene) reactionPrompts() []EventReaction {
	var out []EventReaction
	for _, ev := range sc.drain() {
		if r, ok := ev.(EventReaction); ok {
			out = append(out, r)
		}
	}
	return out
}

func (sc *reactionScene) oaID(t *testing.T) types.FeatureInstanceID {
	t.Helper()
	for _, f := range sc.s.game.state.Actors[sc.reactorID].Features() {
		if f.Type() == types.FeatureOpportunityAttack {
			return f.ID()
		}
	}
	t.Fatal("reactor has no Opportunity Attack")
	return 0
}

func attacked(evts []events.Event, attacker, defender types.ActorID) bool {
	for _, e := range evts {
		if a, ok := e.(events.Attack); ok && a.AttackerID == attacker && a.DefenderID == defender {
			return true
		}
	}
	return false
}

func TestWindow_PromptListsEveryReactionWithReasons(t *testing.T) {
	sc := newReactionScene(t,
		newOptionStub("test.option.extra", nil),
		newOptionStub("test.option.refused", errors.New("refused")))
	sc.input(sc.reactorID, intent.IntentReact{})

	sc.moveAway(t)

	prompts := sc.reactionPrompts()
	if len(prompts) != 1 {
		t.Fatalf("want one reaction prompt, got %d", len(prompts))
	}
	if prompts[0].ActorID != sc.reactorID {
		t.Errorf("prompt ActorID: want %d, got %d", sc.reactorID, prompts[0].ActorID)
	}
	opts := map[string]types.FeatureOption{}
	for _, o := range prompts[0].ReactionOptions {
		opts[o.Name] = o
	}
	if len(opts) != 3 || !opts["Opportunity Attack"].Available() || !opts["test.option.extra"].Available() {
		t.Errorf("want Opportunity Attack and the extra reaction available, got %v", prompts[0].ReactionOptions)
	}
	if got := opts["test.option.refused"].Unavailable; got != "refused" {
		t.Errorf("want the refused reaction listed with its reason, got %q", got)
	}
}

func TestWindow_ReactionUsed_NotAsked(t *testing.T) {
	sc := newReactionScene(t, newOptionStub("test.option.used", nil))
	sc.s.game.ApplyEvents(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction})

	sc.moveAway(t)

	if prompts := sc.reactionPrompts(); len(prompts) != 0 {
		t.Errorf("want no prompt after the reaction is used, got %v", prompts)
	}
}

// TestWindow_PlayerOpportunityAttack sends the player's choice as the client
// does, feature only, and checks the server pins the reactor and the event so
// the Opportunity Attack is made.
func TestWindow_PlayerOpportunityAttack(t *testing.T) {
	sc := newReactionScene(t)
	sc.input(sc.reactorID, intent.IntentReact{FeatureInstanceID: sc.oaID(t)})

	result := sc.moveAway(t)

	if !attacked(result, sc.reactorID, sc.moverID) {
		t.Errorf("want the player's Opportunity Attack on the mover, got %v", result)
	}
}

// TestWindow_WrongKind_Rejected sends an action while the server waits for a
// reaction; it must not be routed.
func TestWindow_WrongKind_Rejected(t *testing.T) {
	sc := newReactionScene(t)
	sc.input(sc.reactorID, intent.IntentEndTurn{TargetActorID: sc.reactorID})

	for _, ev := range sc.moveAway(t) {
		switch ev.(type) {
		case events.TurnEnded, events.Attack:
			t.Errorf("want nothing routed for an action sent during a reaction wait, got %v", ev)
		}
	}
}

// TestRunCombatTurn_ReactionDuringAct_Rejected sends a reaction while the
// server waits for an action; it is dropped and the turn carries on.
func TestRunCombatTurn_ReactionDuringAct_Rejected(t *testing.T) {
	sc := newReactionScene(t)
	g := sc.s.game
	g.combat.index = combatIdx(g, sc.reactorID)
	sc.input(sc.reactorID,
		intent.IntentReact{FeatureInstanceID: sc.oaID(t), Event: sc.leave},
		intent.IntentEndTurn{TargetActorID: sc.reactorID})

	if err := sc.s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn: %v", err)
	}
	if hp := g.state.Actors[sc.moverID].HP(); hp != 20 {
		t.Errorf("a reaction sent during Act must not be routed: mover HP %d, want 20", hp)
	}
	if g.CurrentActor() == sc.reactorID {
		t.Error("want the turn ended by the end-turn intent that followed")
	}
}

// TestRunCombatTurn_ActivationOptionsCarryActor runs the other player's turn
// and checks its activation options name that actor.
func TestRunCombatTurn_ActivationOptionsCarryActor(t *testing.T) {
	sc := newReactionScene(t)
	g := sc.s.game
	g.combat.index = combatIdx(g, sc.otherID)
	sc.input(sc.otherID, intent.IntentEndTurn{TargetActorID: sc.otherID})

	if err := sc.s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn: %v", err)
	}
	var actions []EventActions
	for _, ev := range sc.drain() {
		if a, ok := ev.(EventActions); ok {
			actions = append(actions, a)
		}
	}
	if len(actions) == 0 {
		t.Fatal("want activation options sent before the action")
	}
	a := actions[0]
	if a.ActorID != sc.otherID {
		t.Errorf("ActorID: want %d, got %d", sc.otherID, a.ActorID)
	}
	var rage bool
	for _, o := range a.Options {
		rage = rage || o.Name == "Rage"
	}
	if !rage {
		t.Errorf("want Rage among the options, got %v", a.Options)
	}
}
