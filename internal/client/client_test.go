package client

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/game"
	_ "github.com/dbd/ShellQuest/internal/testutil/fixtures"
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
		AreaSnapshot: game.AreaSnapshot{
			Spec: types.AreaGenerationSpec{Width: 10, Height: 10},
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
		AreaSnapshot: game.AreaSnapshot{Spec: types.AreaGenerationSpec{Width: 10, Height: 10}, ActorPos: map[types.ActorID]types.Pos{playerID: {X: 5, Y: 5}}},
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

	opts := []types.ControllerOption{{Name: "Opportunity Attack"}}
	evts <- game.EventReaction{
		EventSnapshot:   game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)},
		ActorID:         playerID,
		ReactionOptions: opts,
	}
	frame := c.Next()

	if !frame.ReactionPending {
		t.Error("expected ReactionPending=true after EventReaction")
	}
	if len(frame.ReactionOptions) != 1 {
		t.Errorf("ReactionOptions: expected 1, got %d", len(frame.ReactionOptions))
	}
	if frame.ReactionActorID != playerID {
		t.Errorf("ReactionActorID: expected %d, got %d", playerID, frame.ReactionActorID)
	}
}

// TestReact_SendsForTheReactor: with two player actors, a reaction prompt for
// the one whose turn it isn't is answered for that actor.
func TestReact_SendsForTheReactor(t *testing.T) {
	current, reactor := types.ActorID(1), types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{current, reactor}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	oa := types.ControllerOption{ID: 1, Kind: types.OptionReact, FeatureID: types.NewFeatureInstanceID(), Name: "OA"}
	evts <- game.EventReaction{
		EventSnapshot:   game.EventSnapshot{Snapshot: combatSnapshot(current, reactor)},
		ActorID:         reactor,
		ReactionOptions: []types.ControllerOption{oa},
	}
	c.SetFrame(c.Next())
	if err := c.React(oa, 0); err != nil {
		t.Fatalf("React: %v", err)
	}
	if ch := sentChoice(t, cmds, reactor); ch.Option != oa {
		t.Errorf("want the OA option sent, got %+v", ch)
	}
}

// TestDecline_SendsNoOption: declining sends a choice with no option for the
// reactor and clears the pending reaction.
func TestDecline_SendsNoOption(t *testing.T) {
	current, reactor := types.ActorID(1), types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{current, reactor}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventReaction{
		EventSnapshot:   game.EventSnapshot{Snapshot: combatSnapshot(current, reactor)},
		ActorID:         reactor,
		ReactionOptions: []types.ControllerOption{{ID: 1, Kind: types.OptionReact, Name: "OA"}},
	}
	c.SetFrame(c.Next())
	if err := c.Decline(); err != nil {
		t.Fatalf("Decline: %v", err)
	}
	if ch := sentChoice(t, cmds, reactor); ch.Option.ID != 0 {
		t.Errorf("want no option sent, got %+v", ch)
	}
	if c.frame.ReactionPending {
		t.Error("want the pending reaction cleared")
	}
	if err := c.Decline(); err == nil {
		t.Error("want an error with no reaction pending")
	}
}

// TestActorFrame_Options: Option returns the first option of a kind and
// Options all of them, in the order the server listed them.
func TestActorFrame_Options(t *testing.T) {
	a := ActorFrame{ControllerOptions: []types.ControllerOption{
		{Kind: types.OptionMove, Name: "Move"},
		{Kind: types.OptionActivate, Name: "Rage"},
		{Kind: types.OptionAttack, Name: "Attack"},
		{Kind: types.OptionActivate, Name: "Second Wind"},
	}}

	if opt, ok := a.Option(types.OptionActivate); !ok || opt.Name != "Rage" {
		t.Errorf("Option: want the first activate option Rage, got %q, %t", opt.Name, ok)
	}
	if _, ok := a.Option(types.OptionCast); ok {
		t.Error("Option: want no option for a kind that isn't listed")
	}
	got := a.Options(types.OptionActivate)
	if len(got) != 2 || got[0].Name != "Rage" || got[1].Name != "Second Wind" {
		t.Errorf("Options: want [Rage, Second Wind], got %v", got)
	}
	if got := a.Options(types.OptionCast); len(got) != 0 {
		t.Errorf("Options: want none for a kind that isn't listed, got %v", got)
	}
}

// TestValidSpells: the spell list is the available cast options the server
// sent; an unavailable spell and options for other actions are left out.
func TestValidSpells(t *testing.T) {
	current, other := types.ActorID(1), types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{current}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(current, other)}
	c.SetFrame(c.Next())
	if got := c.ValidSpells(); len(got) != 0 {
		t.Fatalf("want no spells before any options arrive, got %v", got)
	}

	evts <- game.EventActions{ActorID: current, Options: []types.ControllerOption{
		{Kind: types.OptionAttack, Name: "Attack"},
		{ID: 2, Kind: types.OptionCast, Name: "Magic Missile", Cost: types.CostBonusAction, Spell: types.SpellMagicMissile, Class: types.ClassWizard},
		{Kind: types.OptionCast, Name: "Burning Hands", Spell: types.SpellBurningHands, Class: types.ClassWizard, Unavailable: "no action left this turn"},
	}}
	c.SetFrame(c.Next())

	got := c.ValidSpells()
	if len(got) != 1 {
		t.Fatalf("want only the available spell, got %v", got)
	}
	if got[0].Key != types.SpellMagicMissile || got[0].ClassKey != types.ClassWizard || got[0].Name != "Magic Missile" {
		t.Errorf("want Magic Missile cast as a wizard, got %+v", got[0])
	}
	if got[0].Option.ID != 2 {
		t.Errorf("want the option the server sent, got ID %d", got[0].Option.ID)
	}
	if got[0].Option.Cost != types.CostBonusAction {
		t.Errorf("want the cost the server sent for the option, got %v", got[0].Option.Cost)
	}
	if got[0].Spec.Key != types.SpellMagicMissile {
		t.Errorf("want the spec read from the registry, got key %q", got[0].Spec.Key)
	}
}

// TestNext_EventActions_PerActor: action options are kept per actor,
// replaced by each push for that actor, and survive the next snapshot.
func TestNext_EventActions_PerActor(t *testing.T) {
	current, other := types.ActorID(1), types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{current, other}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(current, other)}
	c.SetFrame(c.Next())
	push := func(id types.ActorID, names ...string) {
		var opts []types.ControllerOption
		for _, n := range names {
			opts = append(opts, types.ControllerOption{Name: n})
		}
		evts <- game.EventActions{ActorID: id, Options: opts}
		c.SetFrame(c.Next())
	}
	names := func(opts []types.ControllerOption) []string {
		var out []string
		for _, o := range opts {
			out = append(out, o.Name)
		}
		return out
	}

	push(current, "Rage")
	push(other, "Second Wind")
	push(current, "Extend Rage")

	if got := names(c.CurrentActorFrame().ControllerOptions); len(got) != 1 || got[0] != "Extend Rage" {
		t.Errorf("current actor: want only the latest list [Extend Rage], got %v", got)
	}
	if got := names(c.frame.ActorMap[other].ControllerOptions); len(got) != 1 || got[0] != "Second Wind" {
		t.Errorf("other actor: want [Second Wind], got %v", got)
	}

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(current, other)}
	c.SetFrame(c.Next())
	if got := names(c.CurrentActorFrame().ControllerOptions); len(got) != 1 || got[0] != "Extend Rage" {
		t.Errorf("after a snapshot: want the options kept, got %v", got)
	}
}

// The UI appends each frame's log to what it shows, so a frame built without
// a snapshot must be a new frame carrying no log.
func TestNext_EventActions_NewFrameWithoutLog(t *testing.T) {
	current, other := types.ActorID(1), types.ActorID(2)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{current}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	snap := combatSnapshot(current, other)
	snap.LogEvents = []trace.Event{trace.ErrorEvent("logged once", nil)}
	evts <- game.EventSnapshot{Snapshot: snap}
	prev := c.Next()
	c.SetFrame(prev)

	evts <- game.EventActions{ActorID: current, Options: []types.ControllerOption{{Name: "Rage"}}}
	f := c.Next()
	if f == prev {
		t.Fatal("EventActions returned the current frame itself")
	}
	if len(f.Log) != 0 {
		t.Errorf("want no log on the new frame, got %d entries", len(f.Log))
	}
	if len(prev.Log) != 1 {
		t.Errorf("previous frame's log changed: got %d entries", len(prev.Log))
	}
	if len(prev.CurrentActorFrame.ControllerOptions) != 0 {
		t.Error("previous frame's actors changed")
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
	c.SetFrame(c.Next())
	attack := types.ControllerOption{ID: 2, Kind: types.OptionAttack, Name: "Attack"}
	pushOptions(c, evts, playerID, attack)

	if err := c.Attack(aiID); err != nil {
		t.Fatalf("Attack: %v", err)
	}
	ch := sentChoice(t, cmds, playerID)
	if ch.Option.ID != attack.ID || len(ch.Targets) != 1 || ch.Targets[0] != aiID {
		t.Errorf("want the attack option sent with target %d, got %+v", aiID, ch)
	}
}

// TestAttack_NoOption_ReturnsError: with no attack option listed, nothing is
// sent.
func TestAttack_NoOption_ReturnsError(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	c.SetFrame(c.Next())

	if err := c.Attack(2); err == nil {
		t.Error("want an error with no attack option")
	}
	if len(cmds) != 0 {
		t.Errorf("want nothing sent, got %v", <-cmds)
	}
}

func TestEndTurn_SendsCommand(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	c.SetFrame(c.Next())
	end := types.ControllerOption{ID: 3, Kind: types.OptionEndTurn, Name: "End turn"}
	pushOptions(c, evts, playerID, end)

	if err := c.EndTurn(); err != nil {
		t.Fatalf("EndTurn: %v", err)
	}
	if ch := sentChoice(t, cmds, playerID); ch.Option.ID != end.ID {
		t.Errorf("want the end turn option sent, got %+v", ch)
	}
}

func TestMove_SendsCommand(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	c.SetFrame(c.Next())
	move := types.ControllerOption{ID: 1, Kind: types.OptionMove, Name: "Move"}
	pushOptions(c, evts, playerID, move)
	from, _ := c.PlayerPos()

	if err := c.Move(Right); err != nil {
		t.Fatalf("Move(Right): %v", err)
	}
	if ch := sentChoice(t, cmds, playerID); ch.Option.ID != move.ID || ch.Pos != from.AddXY(1, 0) {
		t.Errorf("want the move option sent with the tile to the right of %v, got %+v", from, ch)
	}
}

// TestEquip_SendsItemOption: Equip and Unequip send the option naming the
// item; an item with no such option sends nothing.
func TestEquip_SendsItemOption(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	evts <- game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)}
	c.SetFrame(c.Next())
	dagger, sword := types.ItemInstanceID(7), types.ItemInstanceID(8)
	equip := types.ControllerOption{ID: 4, Kind: types.OptionEquip, Item: dagger}
	unequip := types.ControllerOption{ID: 5, Kind: types.OptionUnequip, Item: sword}
	pushOptions(c, evts, playerID, equip, unequip)

	if err := c.Equip(dagger); err != nil {
		t.Fatalf("Equip: %v", err)
	}
	if ch := sentChoice(t, cmds, playerID); ch.Option.ID != equip.ID {
		t.Errorf("Equip: want the dagger's equip option sent, got %+v", ch)
	}
	if err := c.Unequip(sword); err != nil {
		t.Fatalf("Unequip: %v", err)
	}
	if ch := sentChoice(t, cmds, playerID); ch.Option.ID != unequip.ID {
		t.Errorf("Unequip: want the sword's unequip option sent, got %+v", ch)
	}
	if err := c.Equip(sword); err == nil {
		t.Error("Equip: want an error for an item with no equip option")
	}
	if len(cmds) != 0 {
		t.Errorf("want nothing more sent, got %v", <-cmds)
	}
}

// pushOptions sends opts as id's options and takes the frame built from them.
func pushOptions(c *Client, evts chan game.ServerEvent, id types.ActorID, opts ...types.ControllerOption) {
	evts <- game.EventActions{ActorID: id, Options: opts}
	c.SetFrame(c.Next())
}

// sentChoice takes the next command, which must be a choice for id.
func sentChoice(t *testing.T, cmds chan game.Command, id types.ActorID) types.Choice {
	t.Helper()
	if len(cmds) == 0 {
		t.Fatal("expected a command sent")
	}
	cmd, ok := (<-cmds).(game.CommandChoice)
	if !ok {
		t.Fatalf("expected a CommandChoice, got %T", cmd)
	}
	if cmd.ActorID != id {
		t.Errorf("ActorID: expected %d, got %d", id, cmd.ActorID)
	}
	return cmd.Choice
}

func TestMove_NotInArea_ReturnsError(t *testing.T) {
	playerID := types.ActorID(1)
	cmds, evts := makeChannels()
	c := New([]types.ActorID{playerID}, cmds, evts, trace.NopSink{}, false)
	<-cmds

	// Snapshot with no Area position for player.
	snap := combatSnapshot(playerID, 2)
	delete(snap.AreaSnapshot.ActorPos, playerID)
	evts <- game.EventSnapshot{Snapshot: snap}
	c.Next()

	err := c.Move(Up)
	if err == nil {
		t.Error("expected error when actor not in area")
	}
}

func TestAttack_NotPlayerTurn_ReturnsError(t *testing.T) {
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

	oa := types.ControllerOption{ID: 1, Kind: types.OptionReact, FeatureID: types.NewFeatureInstanceID(), Name: "OA"}
	evts <- game.EventReaction{
		EventSnapshot:   game.EventSnapshot{Snapshot: combatSnapshot(playerID, 2)},
		ActorID:         playerID,
		ReactionOptions: []types.ControllerOption{oa},
	}
	frame := c.Next()
	c.SetFrame(frame)
	if !frame.ReactionPending {
		t.Fatal("expected ReactionPending before React()")
	}

	if err := c.React(oa, 0); err != nil {
		t.Fatalf("React: %v", err)
	}
	cmd := <-cmds
	if cmd.Type() != game.CommandTypeChoice {
		t.Errorf("expected CommandTypeChoice, got %v", cmd.Type())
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

func TestReact_PreservesSelectedSpell(t *testing.T) {
	cmds, evts := makeChannels()
	c := New([]types.ActorID{1}, cmds, evts, trace.NopSink{}, false)
	<-cmds
	c.frame.ReactionActorID = 1
	const featureID types.FeatureInstanceID = 42
	for _, spell := range []types.SpellKey{types.SpellShield, "test.other_reaction"} {
		c.frame.ReactionPending = true
		opt := types.ControllerOption{ID: 1, Kind: types.OptionReact, FeatureID: featureID, Spell: spell, Class: types.ClassWizard}
		if err := c.React(opt, 2); err != nil {
			t.Fatal(err)
		}
		got := sentChoice(t, cmds, 1)
		if got.Option != opt || got.Level != 2 {
			t.Fatalf("lost selected spell: %+v", got)
		}
	}
}
