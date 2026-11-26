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

// optionStub is a reaction to TriggerAfterMove whose CanReact returns canErr.
type optionStub struct {
	testutil.StubFeature
	canErr error
}

func newOptionStub(key types.FeatureKey, canErr error) *optionStub {
	return &optionStub{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: key}, canErr: canErr}
}

func (s *optionStub) ReactionSpec() hooks.ReactionSpec {
	return hooks.ReactionSpec{FeatureInstanceID: s.FeatureID, Name: string(s.FeatureKey), Trigger: types.TriggerAfterMove}
}
func (s *optionStub) CanReact(*hooks.ReactionCtx) error { return s.canErr }
func (s *optionStub) React(*hooks.ReactionCtx) (hooks.ReactionResult, error) {
	return hooks.ReactionResult{}, nil
}

// reactionScene is a player reactor at (1,1) and an AI mover that has just
// moved from (2,1), within the reactor's reach, to (3,1), out of it. The
// reactor has Opportunity Attack plus any extra features.
type reactionScene struct {
	s         *Server
	events    chan ServerEvent
	reactorID types.ActorID
	moverID   types.ActorID
}

func newReactionScene(t *testing.T, reactor *dummies.ActorBuilder, feats ...*optionStub) *reactionScene {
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

	for _, f := range feats {
		reactor.Feature(f)
	}
	r, err := reactor.Name("Rhea").HP(20).Groups(playerGroups...).Build(fac)
	if err != nil {
		t.Fatalf("Build reactor: %v", err)
	}
	m, err := dummies.Actor().Name("Mo").HP(20).Groups(enemyGroups...).Build(fac)
	if err != nil {
		t.Fatalf("Build mover: %v", err)
	}
	for _, p := range []struct {
		a   *state.Actor
		pos types.Pos
	}{{r, types.Pos{X: 1, Y: 1}}, {m, types.Pos{X: 3, Y: 1}}} {
		if err := st.AddActor(p.a); err != nil {
			t.Fatalf("AddActor: %v", err)
		}
		if err := st.World.PlaceActor(p.a.ID(), p.pos); err != nil {
			t.Fatalf("PlaceActor: %v", err)
		}
	}
	g.AddController(r.ID(), controller.NewPlayer(r.ID(), nil))
	g.AddController(m.ID(), controller.NewAI(m.ID()))
	g.StartCombat([]types.ActorID{r.ID(), m.ID()})
	g.SetPlayerIDs([]types.ActorID{r.ID()})

	s, _, evts := newTestServer(g)
	s.events = evts
	// The reactor declines whatever it is offered.
	s.playerInputs[r.ID()] = make(chan intent.Intent, 1)
	s.playerInputs[r.ID()] <- intent.IntentReact{ReactorActorID: r.ID()}
	return &reactionScene{s: s, events: evts, reactorID: r.ID(), moverID: m.ID()}
}

// offered runs collectReactions for the mover's move and returns the options
// the reactor was offered, or nil if it was not asked.
func (sc *reactionScene) offered(t *testing.T) []ReactionOption {
	t.Helper()
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorActorID: sc.moverID,
		InitiatorFromPos: types.Pos{X: 2, Y: 1},
	}
	if _, err := sc.s.collectReactions(rctx); err != nil {
		t.Fatalf("collectReactions: %v", err)
	}
	for {
		select {
		case ev := <-sc.events:
			if r, ok := ev.(EventReaction); ok {
				return r.ReactionOptions
			}
		default:
			return nil
		}
	}
}

func optionNames(opts []ReactionOption) map[string]bool {
	names := map[string]bool{}
	for _, o := range opts {
		names[o.Name] = true
	}
	return names
}

func TestCollectReactions_OffersEveryEligibleReaction(t *testing.T) {
	sc := newReactionScene(t, dummies.Actor(), newOptionStub("test.option.extra", nil))

	names := optionNames(sc.offered(t))
	if len(names) != 2 || !names["Opportunity Attack"] || !names["test.option.extra"] {
		t.Errorf("want Opportunity Attack and test.option.extra offered, got %v", names)
	}
}

func TestCollectReactions_RefusedReactionNotOffered(t *testing.T) {
	sc := newReactionScene(t, dummies.Actor(), newOptionStub("test.option.refused", errors.New("refused")))

	names := optionNames(sc.offered(t))
	if len(names) != 1 || !names["Opportunity Attack"] {
		t.Errorf("want only Opportunity Attack offered, got %v", names)
	}
}

// TestCollectReactions_PlayerOpportunityAttack sends the player's choice as the
// client does, with no trigger or from-position, and checks the server fills
// them in so the Opportunity Attack is made.
func TestCollectReactions_PlayerOpportunityAttack(t *testing.T) {
	sc := newReactionScene(t, dummies.Actor())
	reactor := sc.s.game.state.Actors[sc.reactorID]
	var oaID types.FeatureInstanceID
	for _, f := range reactor.Features() {
		if f.Type() == types.FeatureOpportunityAttack {
			oaID = f.ID()
		}
	}
	sc.s.playerInputs[sc.reactorID] = make(chan intent.Intent, 1)
	sc.s.playerInputs[sc.reactorID] <- intent.IntentReact{ReactorActorID: sc.reactorID, FeatureInstanceID: oaID}

	result, err := sc.s.collectReactions(&hooks.ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorActorID: sc.moverID,
		InitiatorFromPos: types.Pos{X: 2, Y: 1},
	})
	if err != nil {
		t.Fatalf("collectReactions: %v", err)
	}
	var attacked bool
	for _, e := range result {
		if a, ok := e.(events.Attack); ok && a.AttackerID == sc.reactorID && a.DefenderID == sc.moverID {
			attacked = true
		}
	}
	if !attacked {
		t.Errorf("want the player's Opportunity Attack on the mover, got %v", result)
	}
}

func TestCollectReactions_ReactionUsed_NotAsked(t *testing.T) {
	sc := newReactionScene(t, dummies.Actor(), newOptionStub("test.option.used", nil))
	sc.s.game.Apply([]events.Event{events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction}})
	if !sc.s.game.state.Actors[sc.reactorID].TurnBudget().ReactionUsed {
		t.Fatal("setup: reaction not spent")
	}

	if opts := sc.offered(t); opts != nil {
		t.Errorf("want no reaction prompt after the reaction is used, got %v", opts)
	}
}
