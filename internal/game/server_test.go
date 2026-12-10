package game

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// bogusIntent is an intent type unknown to Route, causing ErrUnknownIntent.
type bogusIntent struct{}

func (bogusIntent) Name() string                            { return "bogus" }
func (bogusIntent) Origin() intent.Origin                   { return intent.OriginController }
func (b bogusIntent) WithActor(types.ActorID) intent.Intent { return b }

// choiceFor is the choice a client sends for the first option of kind the
// server lists for id, with targets as the player's picks.
func choiceFor(t *testing.T, g *Game, id types.ActorID, kind types.OptionKind, targets ...types.ActorID) types.Choice {
	t.Helper()
	for _, o := range controller.Options(controller.TurnCtx{ActorID: id, State: g.state}) {
		if o.Kind == kind {
			return types.Choice{Option: o, Targets: targets}
		}
	}
	t.Fatalf("no option of kind %d for actor %d", kind, id)
	return types.Choice{}
}

// queueChoices gives id a buffered choice channel holding chs.
func queueChoices(s *Server, id types.ActorID, chs ...types.Choice) {
	s.playerChoices[id] = make(chan types.Choice, len(chs))
	for _, ch := range chs {
		s.playerChoices[id] <- ch
	}
}

// testPlayer is a player controller whose callbacks do nothing. NewServer
// replaces it, for an actor in g's player IDs, with one wired to the client.
func testPlayer(id types.ActorID) *controller.PlayerController {
	return controller.NewPlayer(id, func(*types.PromptCtx) {}, func([]types.ControllerOption) {}, func([]types.ControllerOption) {})
}

// newTestServer creates a Server with buffered channels for testing.
func newTestServer(g *Game) (*Server, chan Command, chan ServerEvent) {
	cmds := make(chan Command, 10)
	evts := make(chan ServerEvent, 10)
	s := NewServer(g, cmds, evts)
	return s, cmds, evts
}

// combatIdx returns the index of actorID in g.combat.order, or 0 if not found.
func combatIdx(g *Game, actorID types.ActorID) int {
	for i, id := range g.combat.order {
		if id == actorID {
			return i
		}
	}
	return 0
}

// --- Run ---

func TestRun_CancelImmediate(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	if err := s.Run(ServerCtx{Cancel: true}); err != nil {
		t.Fatalf("expected nil on cancel with no reason, got %v", err)
	}
}

func TestRun_CancelWithReason(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	err := s.Run(ServerCtx{Cancel: true, CancelReason: "test reason"})
	if err == nil {
		t.Fatal("expected error when CancelReason set")
	}
	if err.Error() != "test reason" {
		t.Errorf("expected 'test reason', got %q", err.Error())
	}
}

// --- snapshot ---

func TestSnapshot_Updates(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	s.snapshot()
	if _, ok := s.snap.Actors[aliceID]; !ok {
		t.Error("expected Alice in snapshot after snapshot()")
	}
}

// --- eventLoop ---

func TestEventLoop_CommandJoin(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, evts := newTestServer(g)
	s.snapshot()

	cmds <- CommandJoin{}
	close(cmds)
	s.eventLoop()

	if len(evts) == 0 {
		t.Fatal("expected EventSnapshot on CommandJoin")
	}
	if _, ok := (<-evts).(EventSnapshot); !ok {
		t.Error("expected EventSnapshot type")
	}
}

func TestEventLoop_CommandIntent(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	s.playerInputs[aliceID] = make(chan intent.Intent, 5)

	cmds <- CommandIntent{ActorID: aliceID, Intent: intent.IntentEndTurn{TargetActorID: aliceID}}
	close(cmds)
	s.eventLoop()

	if len(s.playerInputs[aliceID]) != 1 {
		t.Fatalf("expected 1 intent forwarded to playerInputs, got %d", len(s.playerInputs[aliceID]))
	}
	got := <-s.playerInputs[aliceID]
	if got == nil || got.Name() != "IntentEndTurn" {
		t.Errorf("expected IntentEndTurn, got %v", got)
	}
}

func TestEventLoop_CommandChoice(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	s.playerChoices[aliceID] = make(chan types.Choice, 5)
	end := choiceFor(t, g, aliceID, types.OptionEndTurn)

	cmds <- CommandChoice{ActorID: aliceID, Choice: end}
	close(cmds)
	s.eventLoop()

	if len(s.playerChoices[aliceID]) != 1 {
		t.Fatalf("expected 1 choice forwarded to playerChoices, got %d", len(s.playerChoices[aliceID]))
	}
	if got := <-s.playerChoices[aliceID]; got.Option.ID != end.Option.ID {
		t.Errorf("expected the end turn choice, got %+v", got)
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestEventLoop_CommandSave_QueuesForTurnLoop(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)

	path := filepath.Join(t.TempDir(), "save.json")
	cmds <- CommandSave{Path: path}
	close(cmds)
	s.eventLoop()

	if fileExists(path) {
		t.Fatal("eventLoop saved directly; want the save queued for the turn loop")
	}
	s.handleSaves()
	if !fileExists(path) {
		t.Errorf("expected save file at %s after handleSaves", path)
	}
}

func TestEventLoop_CommandSave_FullQueueDoesNotBlock(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	dir := t.TempDir()
	go func() {
		for i := range saveQueueSize + 2 {
			cmds <- CommandSave{Path: filepath.Join(dir, fmt.Sprintf("save%d.json", i))}
		}
		close(cmds)
	}()
	done := make(chan struct{})
	go func() {
		s.eventLoop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("eventLoop blocked on a full save queue")
	}
	if len(s.saveReqs) != saveQueueSize {
		t.Errorf("queued saves: want %d, got %d", saveQueueSize, len(s.saveReqs))
	}
}

func TestRunCombatTurn_SavesBeforeAct(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.combat.index = combatIdx(g, bobID)
	s, _, evts := newTestServer(g)
	s.events = evts
	path := filepath.Join(t.TempDir(), "save.json")
	s.saveReqs <- CommandSave{Path: path}

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn (AI): %v", err)
	}
	if !fileExists(path) {
		t.Error("expected save taken before the AI acted")
	}
}

func TestRunCombatTurn_SavesWhileWaitingForPlayerAction(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	s.playerChoices[aliceID] = make(chan types.Choice)
	end := choiceFor(t, g, aliceID, types.OptionEndTurn)

	done := make(chan error, 1)
	go func() { done <- s.runCombatTurn(ServerCtx{}) }()

	path := filepath.Join(t.TempDir(), "save.json")
	s.saveReqs <- CommandSave{Path: path}
	deadline := time.After(2 * time.Second)
	for !fileExists(path) {
		select {
		case <-deadline:
			t.Fatal("save not taken while waiting for the player's action")
		case <-time.After(5 * time.Millisecond):
		}
	}

	s.playerChoices[aliceID] <- end
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runCombatTurn: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("turn did not end after the player's intent")
	}
}

func TestEventLoop_ClosedCmds(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	close(cmds)
	s.eventLoop() // must return without blocking
}

// --- runCombatTurn ---

func TestRunCombatTurn_AIEndsTurn(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.combat.index = combatIdx(g, bobID)
	s, _, evts := newTestServer(g)
	s.events = evts

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn (AI): %v", err)
	}
}

func TestRunCombatTurn_PlayerEndsTurn(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	queueChoices(s, aliceID, choiceFor(t, g, aliceID, types.OptionEndTurn))

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn (player): %v", err)
	}
}

func TestRunCombatTurn_NoController(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	delete(g.controllers, aliceID)

	if err := s.runCombatTurn(ServerCtx{}); err == nil {
		t.Error("expected error when controller is nil")
	}
}

func TestRunCombatTurn_AIError(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.combat.index = combatIdx(g, bobID)
	// Remove Bob from area so AIController.NextIntent returns an error
	delete(g.state.Area.ActorPos, bobID)
	s, _, evts := newTestServer(g)
	s.events = evts

	if err := s.runCombatTurn(ServerCtx{}); err == nil {
		t.Error("expected error when AI actor missing from area")
	}
}

// --- runExplorationTurn ---

// TestRunCombatTurn_SnapshotEmittedMidTurn covers the snapshot path inside
// runCombatTurn that fires after a non-TurnEnded intent (attack).
func TestRunCombatTurn_SnapshotEmittedMidTurn(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	// Attack (produces no TurnEnded) → then EndTurn
	queueChoices(s, aliceID,
		choiceFor(t, g, aliceID, types.OptionAttack, bobID),
		choiceFor(t, g, aliceID, types.OptionEndTurn))

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn mid-turn snapshot: %v", err)
	}
	if len(evts) == 0 {
		t.Error("expected EventSnapshot after non-TurnEnded intent")
	}
}

func TestRunExplorationTurn_PlayerEndsTurn(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, _, evts := newTestServer(g)
	s.events = evts
	queueChoices(s, aliceID, choiceFor(t, g, aliceID, types.OptionEndTurn))

	if err := s.runExplorationTurn(ServerCtx{}); err != nil {
		t.Fatalf("runExplorationTurn: %v", err)
	}
}

// TestRunExplorationTurn_AttackStartsCombat: an attack during exploration starts
// combat and ends the exploration turn by itself, with no end turn queued, so the
// outer loop runs the first combat turn. That combatant's turn has started.
func TestRunExplorationTurn_AttackStartsCombat(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, _, evts := newTestServer(g)
	s.events = evts
	queueChoices(s, aliceID, choiceFor(t, g, aliceID, types.OptionAttack, bobID))

	errCh := make(chan error, 1)
	go func() { errCh <- s.runExplorationTurn(ServerCtx{}) }()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("runExplorationTurn attack→combat: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runExplorationTurn kept running the exploration actor after combat started")
	}

	if g.mode != CombatMode {
		t.Fatal("expected CombatMode after attack in exploration")
	}
	first := g.combat.order[0]
	if g.CurrentActor() != first {
		t.Errorf("current actor = %d, want first combatant %d", g.CurrentActor(), first)
	}
	if b := g.state.Actors[first].TurnBudget(); !reflect.DeepEqual(b, types.TurnBudget{}) {
		t.Errorf("first combatant's budget = %+v, want fresh", b)
	}
}

func TestRunExplorationTurn_NoController(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, _, evts := newTestServer(g)
	s.events = evts
	delete(g.controllers, aliceID)

	if err := s.runExplorationTurn(ServerCtx{}); err == nil {
		t.Error("expected error when controller is nil")
	}
}

func TestRunExplorationTurn_AIEndsTurn(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{bobID})
	s, _, evts := newTestServer(g)
	s.events = evts

	if err := s.runExplorationTurn(ServerCtx{}); err != nil {
		t.Fatalf("runExplorationTurn (AI): %v", err)
	}
}

// --- Run through combat/exploration switch ---

func TestRun_CombatMode_ErrorPropagates(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.combat.index = combatIdx(g, bobID)
	// Removing Bob from the area causes AIController.NextIntent to error.
	delete(g.state.Area.ActorPos, bobID)

	s, cmds, evts := newTestServer(g)
	close(cmds)
	s.events = evts

	err := s.Run(ServerCtx{})
	if err == nil {
		t.Error("expected error propagated from runCombatTurn")
	}
}

func TestRun_ExplorationMode_ErrorPropagates(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})

	s, cmds, evts := newTestServer(g)
	delete(g.controllers, aliceID)
	close(cmds)
	s.events = evts

	err := s.Run(ServerCtx{})
	if err == nil {
		t.Error("expected error propagated from runExplorationTurn")
	}
}

// TestSaveDeferredPastPendingReaction requests a save while Alice's OA prompt is
// pending. A reaction wait is not an action boundary, so the save must stay
// queued until the reaction resolves and the turn loop reaches a boundary.
func TestSaveDeferredPastPendingReaction(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	if err := g.state.Area.PlaceActor(bobID, types.Pos{X: 2, Y: 1}); err != nil {
		t.Fatalf("setup PlaceActor Bob: %v", err)
	}
	s, cmds, evts := newTestServer(g)
	defer close(cmds)
	s.events = evts
	s.snapshot()
	s.playerChoices[aliceID] = make(chan types.Choice)

	done := make(chan error, 1)
	go func() {
		_, err := g.Apply(g.sink, intent.IntentMove{TargetActorID: bobID, TargetPos: types.Pos{X: 3, Y: 2}})
		done <- err
	}()

	deadline := time.After(2 * time.Second)
	for prompted := false; !prompted; {
		select {
		case ev := <-evts:
			_, prompted = ev.(EventReaction)
		case <-deadline:
			t.Fatal("reaction prompt never sent")
		}
	}

	path := filepath.Join(t.TempDir(), "save.json")
	s.saveReqs <- CommandSave{Path: path}
	if fileExists(path) {
		t.Fatal("saved while the reaction was pending")
	}

	s.playerChoices[aliceID] <- types.Choice{} // decline
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Apply: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reaction did not resolve")
	}
	if fileExists(path) || len(s.saveReqs) != 1 {
		t.Fatal("save taken during the operation; want it queued for the next boundary")
	}

	s.handleSaves()
	if !fileExists(path) {
		t.Error("expected save at the next boundary")
	}
}

// TestRunCombatTurn_RouteError covers lines 248-250: Route returns an error,
// NewRouteError is emitted, and the turn loop continues until EndTurn.
func TestRunCombatTurn_RouteError(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	g.controllers[aliceID] = newScriptController(aliceID, bogusIntent{}, intent.IntentEndTurn{TargetActorID: aliceID})

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn: %v", err)
	}
}

// TestRunCombatTurn_DroppedChoice: a player's choice that names no option
// applies nothing, and the turn goes on until the player ends it.
func TestRunCombatTurn_DroppedChoice(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	unknown := types.Choice{Option: types.ControllerOption{ID: 999, Kind: types.OptionEndTurn}}
	queueChoices(s, aliceID, unknown, choiceFor(t, g, aliceID, types.OptionEndTurn))

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn: %v", err)
	}
	if len(s.playerChoices[aliceID]) != 0 {
		t.Error("want both choices read")
	}
}

// TestTurnLoops_EndTurnPinnedToCurrentActor: an end-turn intent naming another
// actor ends only the current actor's turn. Bob rages without an extension, so
// running his end of turn would dispel it; he must still be raging, and it must
// now be his turn.
func TestTurnLoops_EndTurnPinnedToCurrentActor(t *testing.T) {
	cases := []struct {
		name  string
		setup func(g *Game, aliceID, bobID types.ActorID)
		run   func(s *Server) error
	}{
		{
			name: "combat",
			setup: func(g *Game, aliceID, _ types.ActorID) {
				g.combat.index = combatIdx(g, aliceID)
			},
			run: func(s *Server) error { return s.runCombatTurn(ServerCtx{}) },
		},
		{
			name: "exploration",
			setup: func(g *Game, aliceID, bobID types.ActorID) {
				g.StartExploration([]types.ActorID{aliceID, bobID})
				for i, id := range g.exploration.order {
					if id == aliceID {
						g.exploration.index = i
					}
				}
			},
			run: func(s *Server) error { return s.runExplorationTurn(ServerCtx{}) },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, aliceID, bobID := newModeGame(t)
			tc.setup(g, aliceID, bobID)
			g.ApplyEvents(
				events.ApplyEffect{
					TargetID:      bobID,
					SourceActorID: bobID,
					EffectType:    types.EffectRaging,
					ClassKey:      types.ClassBarbarian,
					Duration:      types.DurationIndefinite,
				},
				events.TurnStarted{ActorID: bobID},
			)
			if g.CurrentActor() != aliceID {
				t.Fatalf("setup: current actor = %d, want Alice %d", g.CurrentActor(), aliceID)
			}

			s, _, evts := newTestServer(g)
			s.events = evts
			g.controllers[aliceID] = newScriptController(aliceID, intent.IntentEndTurn{TargetActorID: bobID})

			if err := tc.run(s); err != nil {
				t.Fatalf("turn loop: %v", err)
			}
			if !g.state.Actors[bobID].HasEffect(types.EffectRaging) {
				t.Error("Bob's end of turn ran: his unextended Rage was dispelled")
			}
			if g.CurrentActor() != bobID {
				t.Errorf("current actor = %d, want Bob %d after Alice's turn ended", g.CurrentActor(), bobID)
			}
		})
	}
}

// TestRunExplorationTurn_AIError covers lines 278-280: AI NextIntent returns
// an error when the actor is missing from the area.
func TestRunExplorationTurn_AIError(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{bobID})
	delete(g.state.Area.ActorPos, bobID)
	s, _, evts := newTestServer(g)
	s.events = evts

	if err := s.runExplorationTurn(ServerCtx{}); err == nil {
		t.Error("expected error when AI actor missing from area")
	}
}

// TestRunExplorationTurn_RouteError covers lines 294-296: Route error emitted,
// loop continues until EndTurn.
func TestRunExplorationTurn_RouteError(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, _, evts := newTestServer(g)
	s.events = evts
	g.controllers[aliceID] = newScriptController(aliceID, bogusIntent{}, intent.IntentEndTurn{TargetActorID: aliceID})

	if err := s.runExplorationTurn(ServerCtx{}); err != nil {
		t.Fatalf("runExplorationTurn: %v", err)
	}
}

// TestEventLoop_SaveError covers lines 344-346: save.SaveState fails,
// error is emitted to sink, eventLoop continues cleanly.
func TestEventLoop_SaveError(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)

	cmds <- CommandSave{Path: "/nonexistent/deep/path/save.json"}
	close(cmds)
	s.eventLoop()
}

// TestRun_PostTurnCode covers lines 76-83 (the post-turn block in Run).
//
// Setup: exploration mode, Alice (player) first, Bob (AI) second.
// Bob's area position is deleted before the goroutine starts, so his ActorPos
// is never read concurrently — Alice's EndTurn does not touch Bob's position.
// Sequence: Alice EndTurn → lines 76-83 execute → Bob AI turn errors → Run returns.
func TestRun_PostTurnCode(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID, bobID})
	// Delete Bob's position before the goroutine starts — no concurrent access.
	delete(g.state.Area.ActorPos, bobID)

	s, cmds, evts := newTestServer(g)
	s.events = evts
	queueChoices(s, aliceID, choiceFor(t, g, aliceID, types.OptionEndTurn))
	close(cmds)

	errCh := make(chan error, 1)
	go func() { errCh <- s.Run(ServerCtx{}) }()

	select {
	case err := <-errCh:
		if err == nil {
			t.Error("expected error from Bob's AI turn (no area position)")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return within timeout")
	}
}

// TestAddController_InitializesTurnCtx verifies that AddController initializes
// the turnCtxs entry for the new actor.
func TestAddController_InitializesTurnCtx(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	if _, ok := g.turnCtxs[aliceID]; !ok {
		t.Errorf("expected turnCtx initialized for Alice (%d)", aliceID)
	}
	if _, ok := g.turnCtxs[bobID]; !ok {
		t.Errorf("expected turnCtx initialized for Bob (%d)", bobID)
	}
}

// TestNewEndTurnIntent_AttackedAndTargeted verifies combined fields.
func TestAddController_UsesPlayerController(t *testing.T) {
	g, _, _ := newModeGame(t)
	newID := types.ActorID(50)
	g.AddController(newID, testPlayer(newID))
	if _, ok := g.turnCtxs[newID]; !ok {
		t.Error("expected turnCtx initialized for new player controller")
	}
}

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

// scriptController is a player's controller that emits its intents in order,
// one per Act, so a test can send what no client choice builds.
type scriptController struct {
	stubController
	acts []intent.Intent
}

func newScriptController(id types.ActorID, acts ...intent.Intent) *scriptController {
	return &scriptController{stubController: stubController{id: id}, acts: acts}
}

func (c *scriptController) Act(ctx controller.ControllerCtx, _ controller.TurnCtx) error {
	ctx.Emit(c.acts[0])
	c.acts = c.acts[1:]
	return nil
}
func (c *scriptController) IsPlayer() bool { return true }

// TestAct_RejectsNonControllerIntents: in an action wait, only a controller
// intent is applied. Turn starts, reactions and internal stages are refused.
func TestAct_RejectsNonControllerIntents(t *testing.T) {
	sc := newOpScene(t, nil, nil, 20)
	cases := map[string]intent.Intent{
		"start turn":   intent.IntentStartTurn{ActorID: sc.rhea, TurnNumber: 1},
		"react":        intent.IntentReact{ReactorActorID: sc.rhea},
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
	ctrl := &stubController{id: sc.rhea, act: intent.IntentAttack{AttackerID: sc.cy, DefenderID: sc.mo, Cost: types.CostAction}}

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
		intent.IntentAttack{AttackerID: sc.rhea, DefenderID: sc.mo, Cost: types.CostAction},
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
