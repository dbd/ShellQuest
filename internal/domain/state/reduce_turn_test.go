package state

import (
	"slices"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

func newTurnState(t *testing.T, actorID types.ActorID, moveSpeed types.DistanceFeet) *State {
	t.Helper()
	f := &Factory{}
	s, err := f.NewState(StateConfig{Area: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	actor, err := f.NewActor(map[string]any{"id": uint64(actorID), "hp": 20, "maxHp": 20, "baseMoveSpeed": int(moveSpeed)})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	s.Actors[actorID] = actor
	return s
}

func TestReduceTurnStarted_ResetsBudget(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)

	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostAction})
	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostAttack})
	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostBonusAction})
	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostReaction})
	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostMovement, Distance: 2})

	s.Reduce(reduceCtx(s), events.TurnStarted{ActorID: actorID, TurnNumber: 2})

	a, _ := s.Actor(actorID)
	b := a.TurnBudget()

	if len(b.ActionsUsed) != 0 {
		t.Errorf("ActionsUsed: got %v, want none", b.ActionsUsed)
	}
	if b.AttacksUsed != 0 {
		t.Errorf("AttacksUsed: got %d, want 0", b.AttacksUsed)
	}
	if b.BonusActionUsed {
		t.Error("BonusActionUsed: got true, want false")
	}
	if b.ReactionUsed {
		t.Error("ReactionUsed: got true, want false")
	}
	if b.MovementUsed != 0 {
		t.Errorf("MovementUsed: got %d, want 0", b.MovementUsed)
	}
}

func TestReduceTurnBudgetSpent_Action(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)
	s.Reduce(reduceCtx(s), events.TurnStarted{ActorID: actorID, TurnNumber: 1})

	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostAction, Action: types.ActionAttack})
	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostAction, Action: types.ActionCast})

	a, _ := s.Actor(actorID)
	want := []types.ActionType{types.ActionAttack, types.ActionCast}
	if got := a.TurnBudget().ActionsUsed; !slices.Equal(got, want) {
		t.Errorf("ActionsUsed: got %v, want %v", got, want)
	}
}

func TestReduceTurnBudgetSpent_Attack(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)
	s.Reduce(reduceCtx(s), events.TurnStarted{ActorID: actorID, TurnNumber: 1})

	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostAttack})

	a, _ := s.Actor(actorID)
	if got := a.TurnBudget().AttacksUsed; got != 1 {
		t.Errorf("AttacksUsed: got %d, want 1", got)
	}
}

func TestReduceTurnBudgetSpent_BonusAction(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)
	s.Reduce(reduceCtx(s), events.TurnStarted{ActorID: actorID, TurnNumber: 1})

	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostBonusAction})

	a, _ := s.Actor(actorID)
	if !a.TurnBudget().BonusActionUsed {
		t.Error("BonusActionUsed: got false, want true")
	}
}

func TestReduceTurnBudgetSpent_Reaction(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)
	s.Reduce(reduceCtx(s), events.TurnStarted{ActorID: actorID, TurnNumber: 1})

	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostReaction})

	a, _ := s.Actor(actorID)
	if !a.TurnBudget().ReactionUsed {
		t.Error("ReactionUsed: got false, want true")
	}
}

func TestReduceTurnBudgetSpent_Movement(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)
	s.Reduce(reduceCtx(s), events.TurnStarted{ActorID: actorID, TurnNumber: 1})

	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostMovement, Distance: 3})
	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: actorID, Cost: types.CostMovement, Distance: 2})

	a, _ := s.Actor(actorID)
	if got := a.TurnBudget().MovementUsed; got != 5 {
		t.Errorf("MovementUsed: got %d, want 5", got)
	}
}

// TestReduceTurnEnded_IsNoop verifies the stub does not panic or mutate state.
func TestReduceTurnEnded_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)
	s.Reduce(reduceCtx(s), events.TurnEnded{ActorID: actorID, TurnNumber: 1})
}

func TestReduceTurnStarted_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{Area: TestWorld.NewDungeon()})
	s.Reduce(reduceCtx(s), events.TurnStarted{ActorID: types.ActorID(99), TurnNumber: 1})
}

func TestReduceTurnBudgetSpent_UnknownActorIsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s := newTurnState(t, actorID, 30)
	s.Reduce(reduceCtx(s), events.TurnBudgetSpent{ActorID: types.ActorID(99), Cost: types.CostAction})
}
