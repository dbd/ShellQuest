package client

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	"github.com/dbd/ShellQuest/internal/trace"
)

// makeChannels returns buffered command/event channels for testing.
func makeChannels() (chan game.Command, chan game.ServerEvent) {
	cmds := make(chan game.Command, 10)
	evts := make(chan game.ServerEvent, 10)
	return cmds, evts
}

// combatSnapshot builds a minimal Snapshot in CombatMode with the given actors.
func combatSnapshot(playerID, aiID types.ActorID) game.Snapshot {
	return game.Snapshot{
		Mode: game.CombatMode,
		Actors: map[types.ActorID]game.ActorSnapshot{
			playerID: {ID: playerID, Name: "Alice", HP: 20, MaxHP: 20, Weapon: game.WeaponSnapshot{Name: "Unarmed Strike"}},
			aiID:     {ID: aiID, Name: "Bob", HP: 20, MaxHP: 20},
		},
		Combat: game.CombatSnapshot{
			Order:   []types.ActorID{playerID, aiID},
			Current: playerID,
			Round:   1,
		},
		WorldSnapshot: game.WorldSnapshot{
			Spec: types.WorldGenerationSpec{Width: 10, Height: 10},
			ActorPos: map[types.ActorID]types.Pos{
				playerID: {X: 1, Y: 1},
				aiID:     {X: 3, Y: 3},
			},
		},
	}
}

// explorationSnapshot builds a minimal Snapshot in ExplorationMode.
func explorationSnapshot(playerID types.ActorID) game.Snapshot {
	return game.Snapshot{
		Mode: game.ExplorationMode,
		Actors: map[types.ActorID]game.ActorSnapshot{
			playerID: {ID: playerID, Name: "Explorer", HP: 10, MaxHP: 10},
		},
		Exploration: game.ExplorationSnapshot{
			Order:   []types.ActorID{playerID},
			Current: playerID,
		},
		WorldSnapshot: game.WorldSnapshot{Spec: types.WorldGenerationSpec{Width: 10, Height: 10}, ActorPos: map[types.ActorID]types.Pos{playerID: {X: 5, Y: 5}}},
	}
}

// --- New ---

func TestNew_SendsCommandJoin(t *testing.T) {
	cmds, evts := makeChannels()
	playerID := types.ActorID(1)
	New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	if len(cmds) == 0 {
		t.Fatal("expected CommandJoin to be sent on construction")
	}
	cmd := <-cmds
	if cmd.Type() != game.CommandTypeJoin {
		t.Errorf("expected CommandTypeJoin, got %v", cmd.Type())
	}
}

// --- IsPlayerTurn ---

func TestIsPlayerTurn_True(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds // drain CommandJoin

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	c.Next()

	if !c.IsPlayerTurn() {
		t.Error("expected IsPlayerTurn=true when current actor is player")
	}
}

func TestIsPlayerTurn_False(t *testing.T) {
	playerID := types.ActorID(1)
	aiID := types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds // drain CommandJoin

	snap := combatSnapshot(playerID, aiID)
	snap.Combat.Current = aiID // AI's turn
	evts <- game.EventSnapshot{Snapshot: snap}
	c.Next()

	if c.IsPlayerTurn() {
		t.Error("expected IsPlayerTurn=false when current actor is AI")
	}
}

// --- Next / applySnapshot ---

func TestNext_EventSnapshot_CombatMode(t *testing.T) {
	playerID := types.ActorID(1)
	aiID := types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, aiID)}
	frame := c.Next()

	if frame.Mode != "Combat" {
		t.Errorf("Mode: expected Combat, got %q", frame.Mode)
	}
	if frame.Round != 1 {
		t.Errorf("Round: expected 1, got %d", frame.Round)
	}
	if len(frame.Actors) != 2 {
		t.Errorf("Actors: expected 2, got %d", len(frame.Actors))
	}
	if !frame.NeedsInput {
		t.Error("NeedsInput: expected true when player's turn")
	}
}

func TestNext_EventSnapshot_ExplorationMode(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: explorationSnapshot(playerID)}
	frame := c.Next()

	if frame.Mode != "Exploration" {
		t.Errorf("Mode: expected Exploration, got %q", frame.Mode)
	}
	if frame.Round != 0 {
		t.Errorf("Round: expected 0 in exploration, got %d", frame.Round)
	}
}

func TestNext_EventReroll_SetsPending(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventPrompt{
		EventSnapshot: game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)},
		Prompt:        types.PromptCtx{Title: "test", Description: "Yup it's a test", Boolean: true},
	}
	frame := c.Next()

	if !frame.PromptPending {
		t.Error("expected RerollPending=true after EventReroll")
	}
}

func TestNext_EventReaction_SetsPending(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	opts := []game.ReactionOption{{Name: "Opportunity Attack"}}
	evts <- game.EventReaction{
		EventSnapshot:   game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)},
		ReactionOptions: opts,
		Trigger:         types.TriggerAfterMove,
	}
	frame := c.Next()

	if !frame.ReactionPending {
		t.Error("expected ReactionPending=true after EventReaction")
	}
	if len(frame.ReactionOptions) != 1 {
		t.Errorf("ReactionOptions: expected 1, got %d", len(frame.ReactionOptions))
	}
	if frame.ReactionTrigger != types.TriggerAfterMove {
		t.Errorf("ReactionTrigger: expected TriggerAfterMove, got %v", frame.ReactionTrigger)
	}
}

// --- Actor map ---

func TestApplySnapshot_ActorMap_PlayerPos(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	frame := c.Next()

	pos, ok := frame.Map.ActorPos[playerID]
	if !ok || pos != (types.Pos{X: 1, Y: 1}) {
		t.Errorf("expected player at (1,1), got %v ok=%v", pos, ok)
	}
}

func TestApplySnapshot_ActorMap_EnemyPos(t *testing.T) {
	playerID := types.ActorID(1)
	aiID := types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, aiID)}
	frame := c.Next()

	pos, ok := frame.Map.ActorPos[aiID]
	if !ok || pos != (types.Pos{X: 3, Y: 3}) {
		t.Errorf("expected enemy at (3,3), got %v ok=%v", pos, ok)
	}
}

func TestApplySnapshot_ActorMap_DeadActor(t *testing.T) {
	playerID := types.ActorID(1)
	aiID := types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	snap := combatSnapshot(playerID, aiID)
	ai := snap.Actors[aiID]
	ai.Dead = true
	snap.Actors[aiID] = ai
	evts <- game.EventSnapshot{Snapshot: snap}
	frame := c.Next()

	af, ok := frame.ActorMap[aiID]
	if !ok || !af.IsDead() {
		t.Errorf("expected dead actor in ActorMap, ok=%v dead=%v", ok, af.IsDead())
	}
}

func TestApplySnapshot_ActorMap_EmptyCell(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	frame := c.Next()

	_, occupied := frame.Map.Occupant[types.Pos{X: 0, Y: 0}]
	if occupied {
		t.Errorf("expected (0,0) to be empty")
	}
}

// --- Player actions ---

func TestAttack_SendsCommand(t *testing.T) {
	playerID := types.ActorID(1)
	aiID := types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds // drain join

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, aiID)}
	c.Next()

	if err := c.Attack(aiID); err != nil {
		t.Fatalf("Attack: %v", err)
	}
	if len(cmds) == 0 {
		t.Fatal("expected command sent after Attack")
	}
	cmd := <-cmds
	ci, ok := cmd.(game.CommandIntent)
	if !ok {
		t.Fatalf("expected CommandIntent, got %T", cmd)
	}
	if ci.ActorID != playerID {
		t.Errorf("ActorID: expected %d, got %d", playerID, ci.ActorID)
	}
}

func TestEndTurn_SendsCommand(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	c.Next()

	if err := c.EndTurn(); err != nil {
		t.Fatalf("EndTurn: %v", err)
	}
	<-cmds // drain the intent
}

func TestMove_SendsCommand(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	c.SetFrame(c.Next())

	if err := c.Move(Right); err != nil {
		t.Fatalf("Move(Right): %v", err)
	}
	if len(cmds) == 0 {
		t.Fatal("expected command sent after Move")
	}
	<-cmds
}

func TestMove_NotInWorld_ReturnsError(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	// Snapshot with no world position for player.
	snap := combatSnapshot(playerID, 2)
	delete(snap.WorldSnapshot.ActorPos, playerID)
	evts <- game.EventSnapshot{Snapshot: snap}
	c.Next()

	err := c.Move(Up)
	if err == nil {
		t.Error("expected error when actor not in world")
	}
}

func TestSendIntent_NotPlayerTurn_ReturnsError(t *testing.T) {
	playerID := types.ActorID(1)
	aiID := types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	snap := combatSnapshot(playerID, aiID)
	snap.Combat.Current = aiID // AI's turn
	evts <- game.EventSnapshot{Snapshot: snap}
	c.Next()

	err := c.Attack(playerID)
	if err == nil {
		t.Error("expected error when trying to act on AI's turn")
	}
}

func TestReroll_ClearsFlag(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds
	p := types.PromptCtx{Title: "test", Description: "Yup it's a test", Boolean: true}

	evts <- game.EventPrompt{
		EventSnapshot: game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)},
		Prompt:        p,
	}
	c.Next()

	if err := c.PromptResponse(p); err != nil {
		t.Fatalf("PromptResponse: %v", err)
	}
	if len(cmds) == 0 {
		t.Fatal("expected command sent after Reroll")
	}
	<-cmds
}

func TestReact_ClearsFlags(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	featID := types.NewFeatureInstanceID()
	evts <- game.EventReaction{
		EventSnapshot:   game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)},
		ReactionOptions: []game.ReactionOption{{FeatureInstanceID: featID, Name: "OA"}},
		Trigger:         types.TriggerAfterMove,
	}
	frame := c.Next()
	c.SetFrame(frame)
	if !frame.ReactionPending {
		t.Fatal("expected ReactionPending before React()")
	}

	if err := c.React(featID); err != nil {
		t.Fatalf("React: %v", err)
	}
	cmd := <-cmds
	if cmd.Type() != game.CommandTypeIntent {
		t.Errorf("expected CommandTypeIntent, got %v", cmd.Type())
	}
	// React() clears ReactionPending on the frame directly.
	if frame.ReactionPending {
		t.Error("expected ReactionPending cleared after React()")
	}
}

func TestSave_SendsCommand(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds // drain join

	c.Save()
	if len(cmds) == 0 {
		t.Fatal("expected CommandSave to be sent")
	}
	cmd := <-cmds
	if cmd.Type() != game.CommandTypeSave {
		t.Errorf("expected CommandTypeSave, got %v", cmd.Type())
	}
}
