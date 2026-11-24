package game

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// bogusIntent is an intent type unknown to Route, causing ErrUnknownIntent.
type bogusIntent struct{}

func (bogusIntent) Name() string { return "bogus" }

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

// --- reactionCtxFor ---

func TestReactionCtxFor_Attack(t *testing.T) {
	ctx := reactionCtxFor(events.Attack{AttackerID: 1, DefenderID: 2})
	if ctx == nil {
		t.Fatal("expected non-nil ctx")
	}
	if ctx.Trigger != types.TriggerAfterAttack {
		t.Errorf("expected TriggerAfterAttack, got %v", ctx.Trigger)
	}
	if ctx.InitiatorActorID != 1 || ctx.ReactorActorID != 2 {
		t.Errorf("wrong actor IDs: initiator=%d reactor=%d", ctx.InitiatorActorID, ctx.ReactorActorID)
	}
}

func TestReactionCtxFor_DealDamage(t *testing.T) {
	ctx := reactionCtxFor(events.DealDamage{AttackerID: 3, DefenderID: 4})
	if ctx == nil {
		t.Fatal("expected non-nil ctx")
	}
	if ctx.Trigger != types.TriggerAfterDamage {
		t.Errorf("expected TriggerAfterDamage, got %v", ctx.Trigger)
	}
	if ctx.InitiatorActorID != 3 || ctx.ReactorActorID != 4 {
		t.Errorf("wrong actor IDs: initiator=%d reactor=%d", ctx.InitiatorActorID, ctx.ReactorActorID)
	}
}

func TestReactionCtxFor_Move(t *testing.T) {
	from := types.Pos{X: 2, Y: 1}
	ctx := reactionCtxFor(events.Move{TargetActorID: 5, FromPos: from})
	if ctx == nil {
		t.Fatal("expected non-nil ctx")
	}
	if ctx.Trigger != types.TriggerAfterMove {
		t.Errorf("expected TriggerAfterMove, got %v", ctx.Trigger)
	}
	if ctx.InitiatorActorID != 5 {
		t.Errorf("expected InitiatorActorID=5, got %d", ctx.InitiatorActorID)
	}
	if ctx.InitiatorFromPos != from {
		t.Errorf("expected FromPos=%v, got %v", from, ctx.InitiatorFromPos)
	}
}

func TestReactionCtxFor_Other(t *testing.T) {
	ctx := reactionCtxFor(events.TurnEnded{})
	if ctx != nil {
		t.Errorf("expected nil ctx for TurnEnded, got %+v", ctx)
	}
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
	s.playerInputs[aliceID] = make(chan intent.Intent)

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

	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}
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

// --- processEvents ---

func TestProcessEvents_Empty(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	if err := s.processEvents(nil); err != nil {
		t.Fatalf("processEvents(nil): %v", err)
	}
}

func TestProcessEvents_TurnEnded(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	if err := s.processEvents([]events.Event{events.TurnEnded{ActorID: aliceID}}); err != nil {
		t.Fatalf("processEvents(TurnEnded): %v", err)
	}
}

// --- collectReactions ---

func TestCollectReactions_NoReactionHooks(t *testing.T) {
	g, _, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterAttack,
		InitiatorActorID: types.ActorID(999),
	}
	result, err := s.collectReactions(rctx)
	if err != nil {
		t.Fatalf("collectReactions: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 reactions with no hooks, got %d", len(result))
	}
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
	s.playerInputs[aliceID] = make(chan intent.Intent, 1)
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn (player): %v", err)
	}
}

func TestRunCombatTurn_NoController(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	delete(g.controllers, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts

	if err := s.runCombatTurn(ServerCtx{}); err == nil {
		t.Error("expected error when controller is nil")
	}
}

func TestRunCombatTurn_AIError(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.combat.index = combatIdx(g, bobID)
	// Remove Bob from world so AIController.NextIntent returns an error
	delete(g.state.World.ActorPos, bobID)
	s, _, evts := newTestServer(g)
	s.events = evts

	if err := s.runCombatTurn(ServerCtx{}); err == nil {
		t.Error("expected error when AI actor missing from world")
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
	s.playerInputs[aliceID] = make(chan intent.Intent, 2)
	// Attack (produces no TurnEnded) → then EndTurn
	s.playerInputs[aliceID] <- intent.IntentAttack{AttackerID: aliceID, DefenderID: bobID}
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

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
	s.playerInputs[aliceID] = make(chan intent.Intent, 1)
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

	if err := s.runExplorationTurn(ServerCtx{}); err != nil {
		t.Fatalf("runExplorationTurn: %v", err)
	}
}

// TestRunExplorationTurn_AttackStartsCombat covers the TypeAttack branch that
// calls StartCombat and emits a snapshot before the EndTurn.
func TestRunExplorationTurn_AttackStartsCombat(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, _, evts := newTestServer(g)
	s.events = evts
	s.playerInputs[aliceID] = make(chan intent.Intent, 2)
	s.playerInputs[aliceID] <- intent.IntentAttack{AttackerID: aliceID, DefenderID: bobID}
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

	if err := s.runExplorationTurn(ServerCtx{}); err != nil {
		t.Fatalf("runExplorationTurn attack→combat: %v", err)
	}
	if g.mode != CombatMode {
		t.Error("expected CombatMode after attack in exploration")
	}
}

func TestRunExplorationTurn_NoController(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	delete(g.controllers, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts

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
	// Removing Bob from the world causes AIController.NextIntent to error.
	delete(g.state.World.ActorPos, bobID)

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
	delete(g.controllers, aliceID)

	s, cmds, evts := newTestServer(g)
	close(cmds)
	s.events = evts

	err := s.Run(ServerCtx{})
	if err == nil {
		t.Error("expected error propagated from runExplorationTurn")
	}
}

// --- processEvents with reaction context ---

// TestProcessEvents_MoveTriggersOA exercises the deep path: Move event →
// collectReactions → Bob's OA matches → AI controller reacts → attack events returned.
func TestProcessEvents_MoveTriggersOA(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	// Alice at (1,1), Bob at (3,3). Move Alice FROM (2,3) [adjacent to Bob] TO (2,1).
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	evts := []events.Event{events.Move{
		TargetActorID: aliceID,
		TargetPos:     types.Pos{X: 2, Y: 1},
		FromPos:       types.Pos{X: 2, Y: 3},
	}}
	if err := s.processEvents(evts); err != nil {
		t.Fatalf("processEvents(Move→OA): %v", err)
	}
}

func TestProcessEvents_WithReactionCtx(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	// Attack event triggers collectReactions; actors have no hooks so result is empty.
	evts := []events.Event{events.Attack{AttackerID: aliceID, DefenderID: bobID}}
	if err := s.processEvents(evts); err != nil {
		t.Fatalf("processEvents(Attack): %v", err)
	}
}

// --- collectReactions with actors present ---

// TestCollectReactions_FullLoop exercises the inner loop body (actor/position lookups,
// hook check) with Alice as initiator so Bob is evaluated as reactor candidate.
// Neither actor has reaction hooks registered so available remains empty.
func TestCollectReactions_FullLoop(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorActorID: aliceID,
	}
	result, err := s.collectReactions(rctx)
	if err != nil {
		t.Fatalf("collectReactions: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 reactions, got %d", len(result))
	}
}

// TestCollectReactions_PlayerReacts exercises the player-controller branch of
// collectReactions. Bob moves away from Alice (from adjacent), so Alice's OA
// triggers. Alice declines via InvalidFeatureInstanceID.
func TestCollectReactions_PlayerReacts(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	// Move Bob to (2,3) so after the event, ipos=(2,3) is non-adjacent to Alice(1,1).
	// FromPos=(2,1) is adjacent to Alice(1,1), triggering OA eligibility.
	if err := g.state.World.PlaceActor(bobID, types.Pos{X: 2, Y: 1}); err != nil {
		t.Fatalf("setup PlaceActor Bob: %v", err)
	}
	s, cmds, evts := newTestServer(g)
	defer close(cmds)
	s.events = evts
	s.snapshot()
	// Preload Alice's reaction intent: declining (zero FeatureInstanceID = invalid).
	s.playerInputs[aliceID] = make(chan intent.Intent, 1)
	s.playerInputs[aliceID] <- intent.IntentReact{
		ReactorActorID:   aliceID,
		InitiatorActorID: bobID,
	}
	// Move event: Bob moves FROM (2,1) [adjacent to Alice] TO (2,3) [not adjacent].
	// This triggers Alice's OA check (she's a PlayerController).
	evts2 := []events.Event{events.Move{
		TargetActorID: bobID,
		TargetPos:     types.Pos{X: 2, Y: 3},
		FromPos:       types.Pos{X: 2, Y: 1},
	}}
	if err := s.processEvents(evts2); err != nil {
		t.Fatalf("processEvents(Move→player OA): %v", err)
	}
}

// TestSaveDeferredPastPendingReaction requests a save while Alice's OA prompt is
// pending. A reaction wait is not an action boundary, so the save must stay
// queued until the reaction resolves and the turn loop reaches a boundary.
func TestSaveDeferredPastPendingReaction(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	if err := g.state.World.PlaceActor(bobID, types.Pos{X: 2, Y: 1}); err != nil {
		t.Fatalf("setup PlaceActor Bob: %v", err)
	}
	s, cmds, evts := newTestServer(g)
	defer close(cmds)
	s.events = evts
	s.snapshot()
	s.playerInputs[aliceID] = make(chan intent.Intent)

	done := make(chan error, 1)
	go func() {
		done <- s.processEvents([]events.Event{events.Move{
			TargetActorID: bobID,
			TargetPos:     types.Pos{X: 2, Y: 3},
			FromPos:       types.Pos{X: 2, Y: 1},
		}})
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

	s.playerInputs[aliceID] <- intent.IntentReact{ReactorActorID: aliceID, InitiatorActorID: bobID}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("processEvents: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reaction did not resolve")
	}
	if fileExists(path) || len(s.saveReqs) != 1 {
		t.Fatal("save taken during event processing; want it queued for the next boundary")
	}

	s.handleSaves()
	if !fileExists(path) {
		t.Error("expected save at the next boundary")
	}
}

func TestCollectReactions_ExplorationMode(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorActorID: types.ActorID(999),
	}
	result, err := s.collectReactions(rctx)
	if err != nil {
		t.Fatalf("collectReactions exploration: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 reactions, got %d", len(result))
	}
}

// TestCollectReactions_ReactorMissingFromState covers the continue at line 126:
// actor is in combat.order but not in state.Actors.
func TestCollectReactions_ReactorMissingFromState(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	fakeID := types.ActorID(9999)
	g.combat.order = append(g.combat.order, fakeID)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterAttack,
		InitiatorActorID: aliceID,
	}
	if _, err := s.collectReactions(rctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestCollectReactions_ReactorMissingFromWorld covers the continue at line 130:
// actor is in state.Actors but not in world.
func TestCollectReactions_ReactorMissingFromWorld(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	delete(g.state.World.ActorPos, bobID)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterAttack,
		InitiatorActorID: aliceID,
	}
	if _, err := s.collectReactions(rctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestCollectReactions_InitiatorMissingFromState covers the continue at line 138:
// initiator is in world but not in state.Actors.
func TestCollectReactions_InitiatorMissingFromState(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	delete(g.state.Actors, aliceID)
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorActorID: aliceID,
	}
	if _, err := s.collectReactions(rctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestCollectReactions_NoController covers lines 200-201: reactor has eligible hooks
// but its controller entry is absent so ri stays nil and is skipped.
func TestCollectReactions_NoController(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	delete(g.controllers, aliceID) // Alice is eligible reactor but has no controller
	s, cmds, _ := newTestServer(g)
	defer close(cmds)
	// Bob (initiator) moved FROM (2,1) adjacent to Alice (1,1) TO current pos (3,3)
	// non-adjacent — Alice's OA is eligible, but she has no controller.
	rctx := &hooks.ReactionCtx{
		Trigger:          types.TriggerAfterMove,
		InitiatorActorID: bobID,
		InitiatorFromPos: types.Pos{X: 2, Y: 1},
	}
	if _, err := s.collectReactions(rctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestCollectReactions_PlayerAcceptsReaction covers lines 185-188: the player
// accepts the OA with a valid FeatureInstanceID so the intent is forwarded to Route.
func TestCollectReactions_PlayerAcceptsReaction(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	// Place Bob adjacent to Alice so FromPos qualifies.
	if err := g.state.World.PlaceActor(bobID, types.Pos{X: 2, Y: 1}); err != nil {
		t.Fatalf("setup PlaceActor: %v", err)
	}
	s, cmds, evts := newTestServer(g)
	defer close(cmds)
	s.events = evts
	s.snapshot()

	oaHooks := hooks.Of[hooks.Reaction](g.state.Actors[aliceID].Hooks())
	if len(oaHooks) == 0 {
		t.Fatal("Alice has no reaction hooks")
	}
	oaID := oaHooks[0].ID()

	s.playerInputs[aliceID] = make(chan intent.Intent, 1)
	s.playerInputs[aliceID] <- intent.IntentReact{
		ReactorActorID:    aliceID,
		FeatureInstanceID: oaID,
		Trigger:           types.TriggerAfterMove,
	}

	// Bob moves FROM (2,1) [adjacent to Alice (1,1)] TO (2,3) [non-adjacent].
	evtList := []events.Event{events.Move{
		TargetActorID: bobID,
		TargetPos:     types.Pos{X: 2, Y: 3},
		FromPos:       types.Pos{X: 2, Y: 1},
	}}
	if err := s.processEvents(evtList); err != nil {
		t.Fatalf("processEvents: %v", err)
	}
}

// TestRunCombatTurn_RouteError covers lines 248-250: Route returns an error,
// NewRouteError is emitted, and the turn loop continues until EndTurn.
func TestRunCombatTurn_RouteError(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	s.playerInputs[aliceID] = make(chan intent.Intent, 2)
	s.playerInputs[aliceID] <- bogusIntent{}
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn: %v", err)
	}
}

// TestRunExplorationTurn_AIError covers lines 278-280: AI NextIntent returns
// an error when the actor is missing from the world.
func TestRunExplorationTurn_AIError(t *testing.T) {
	g, _, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{bobID})
	delete(g.state.World.ActorPos, bobID)
	s, _, evts := newTestServer(g)
	s.events = evts

	if err := s.runExplorationTurn(ServerCtx{}); err == nil {
		t.Error("expected error when AI actor missing from world")
	}
}

// TestRunExplorationTurn_RouteError covers lines 294-296: Route error emitted,
// loop continues until EndTurn.
func TestRunExplorationTurn_RouteError(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, _, evts := newTestServer(g)
	s.events = evts
	s.playerInputs[aliceID] = make(chan intent.Intent, 2)
	s.playerInputs[aliceID] <- bogusIntent{}
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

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
// Bob's world position is deleted before the goroutine starts, so his ActorPos
// is never read concurrently — Alice's EndTurn does not touch Bob's position.
// Sequence: Alice EndTurn → lines 76-83 execute → Bob AI turn errors → Run returns.
func TestRun_PostTurnCode(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID, bobID})
	// Delete Bob's position before the goroutine starts — no concurrent access.
	delete(g.state.World.ActorPos, bobID)

	s, cmds, evts := newTestServer(g)
	s.events = evts
	s.playerInputs[aliceID] = make(chan intent.Intent, 1)
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}
	close(cmds)

	errCh := make(chan error, 1)
	go func() { errCh <- s.Run(ServerCtx{}) }()

	select {
	case err := <-errCh:
		if err == nil {
			t.Error("expected error from Bob's AI turn (no world position)")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return within timeout")
	}
}

// --- Targeted event tracking ---

func TestRunCombatTurn_TargetedUpdatesCtx(t *testing.T) {
	g, aliceID, bobID := newArmedModeGame(t)
	g.combat.index = combatIdx(g, aliceID)
	s, _, evts := newTestServer(g)
	s.events = evts
	s.playerInputs[aliceID] = make(chan intent.Intent, 2)
	// Attack generates Targeted event → then EndTurn.
	s.playerInputs[aliceID] <- intent.IntentAttack{AttackerID: aliceID, DefenderID: bobID, BaseDamage: 1, DamageType: types.DamageSlashing}
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

	if err := s.runCombatTurn(ServerCtx{}); err != nil {
		t.Fatalf("runCombatTurn: %v", err)
	}
	if g.turnCtxs[bobID].LastTargeterID != aliceID {
		t.Errorf("expected Bob's LastTargeterID=%d, got %d", aliceID, g.turnCtxs[bobID].LastTargeterID)
	}
}

// TestRunExplorationTurn_TargetedPreservedAcrossTurn verifies that a Targeted ctx
// set during the exploration turn (e.g. from a reaction attack) is preserved after
// EndTurn — the update happens in the evts loop and is not discarded.
func TestRunExplorationTurn_TargetedPreservedAcrossTurn(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	s, _, evts := newTestServer(g)
	s.events = evts

	// Manually set Bob's LastTargeterID (simulates a Targeted event having been processed).
	tctx := g.turnCtxs[bobID]
	tctx.LastTargeterID = aliceID
	g.turnCtxs[bobID] = tctx

	s.playerInputs[aliceID] = make(chan intent.Intent, 1)
	s.playerInputs[aliceID] <- intent.IntentEndTurn{TargetActorID: aliceID}

	if err := s.runExplorationTurn(ServerCtx{}); err != nil {
		t.Fatalf("runExplorationTurn: %v", err)
	}
	// Alice ended her turn; AdvanceTurn resets Alice's ctx. Bob's ctx should be unchanged.
	if g.turnCtxs[bobID].LastTargeterID != aliceID {
		t.Errorf("expected Bob's LastTargeterID preserved=%d, got %d", aliceID, g.turnCtxs[bobID].LastTargeterID)
	}
}

// --- AdvanceTurn turnCtx reset ---

func TestAdvanceTurn_Combat_ResetsPreviousActorCtx(t *testing.T) {
	g, aliceID, bobID := newModeGame(t)
	// Alice is current. Set a LastTargeterID on both actors.
	g.combat.index = combatIdx(g, aliceID)
	attackerID := types.ActorID(99)
	tctxA := g.turnCtxs[aliceID]
	tctxA.LastTargeterID = attackerID
	g.turnCtxs[aliceID] = tctxA
	tctxB := g.turnCtxs[bobID]
	tctxB.LastTargeterID = aliceID
	g.turnCtxs[bobID] = tctxB

	if err := g.AdvanceTurn(); err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	// Alice's ctx (previous actor) should be reset.
	if g.turnCtxs[aliceID].LastTargeterID != types.InvalidActorID {
		t.Errorf("expected Alice's LastTargeterID reset, got %d", g.turnCtxs[aliceID].LastTargeterID)
	}
	// Bob's ctx (new current actor) should NOT be reset — preserves Targeted info.
	if g.turnCtxs[bobID].LastTargeterID != aliceID {
		t.Errorf("expected Bob's LastTargeterID preserved=%d, got %d", aliceID, g.turnCtxs[bobID].LastTargeterID)
	}
}

func TestAdvanceTurn_Exploration_ResetsPreviousActorCtx(t *testing.T) {
	g, aliceID, _ := newModeGame(t)
	g.StartExploration([]types.ActorID{aliceID})
	attackerID := types.ActorID(99)
	tctx := g.turnCtxs[aliceID]
	tctx.LastTargeterID = attackerID
	g.turnCtxs[aliceID] = tctx

	if err := g.AdvanceTurn(); err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	// Single actor wraps to same — previous actor == current actor, so Alice is reset.
	if g.turnCtxs[aliceID].LastTargeterID != types.InvalidActorID {
		t.Errorf("expected Alice's LastTargeterID reset, got %d", g.turnCtxs[aliceID].LastTargeterID)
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
	g.AddController(newID, controller.NewPlayer(newID, nil))
	if _, ok := g.turnCtxs[newID]; !ok {
		t.Error("expected turnCtx initialized for new player controller")
	}
}
