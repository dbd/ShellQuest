package rules

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/faction"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func actor(stats types.Stats, move types.DistanceFeet, budget types.TurnBudget) *testutil.Actor {
	a := testutil.NewMockActor(0)
	a.WithStats(stats).WithMovement(move).WithTurnBudget(budget)
	return a
}

func TestAC(t *testing.T) {
	data := []struct {
		dex int
		out int
	}{
		{10, 10}, // +0
		{14, 12}, // +2
		{8, 9},   // -1
	}
	for _, d := range data {
		a := actor(types.Stats{Dex: d.dex}, 30, types.TurnBudget{})
		if got := AC(a, ArmorClassCtx{}); got != d.out {
			t.Errorf("AC(dex=%d): expected %d, got %d", d.dex, d.out, got)
		}
	}
}

func TestModifier(t *testing.T) {
	a := actor(types.Stats{Str: 18}, 30, types.TurnBudget{})
	if got := Modifier(a, types.Strength); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}
}

func TestMaxMovement(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if got := MaxMovement(a); got != 30 {
		t.Errorf("expected 30, got %d", got)
	}
}

func TestMaxActions(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if got := MaxActions(a); got != 1 {
		t.Errorf("expected 1, got %d", got)
	}
}

func TestMaxAttacks(t *testing.T) {
	a := actor(types.Stats{}, 30, types.TurnBudget{})
	if got := MaxAttacks(a); got != 1 {
		t.Errorf("expected 1, got %d", got)
	}
}

func TestCanAct(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{ActionsUsed: 0}, true},
		{types.TurnBudget{ActionsUsed: 1}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasAction(a); got != d.out {
			t.Errorf("CanAct(actionsUsed=%d): expected %t, got %t", d.budget.ActionsUsed, d.out, got)
		}
	}
}

func TestCanAttack(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{AttacksUsed: 0}, true},
		{types.TurnBudget{AttacksUsed: 1}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasAttack(a); got != d.out {
			t.Errorf("CanAttack(attacksUsed=%d): expected %t, got %t", d.budget.AttacksUsed, d.out, got)
		}
	}
}

func TestCanBonusAct(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{BonusActionUsed: false}, true},
		{types.TurnBudget{BonusActionUsed: true}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasBonusAct(a); got != d.out {
			t.Errorf("CanBonusAct(used=%v): expected %t, got %t", d.budget.BonusActionUsed, d.out, got)
		}
	}
}

func TestCanReact(t *testing.T) {
	data := []struct {
		budget types.TurnBudget
		out    bool
	}{
		{types.TurnBudget{ReactionUsed: false}, true},
		{types.TurnBudget{ReactionUsed: true}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, 30, d.budget)
		if got := HasReaction(a); got != d.out {
			t.Errorf("CanReact(used=%v): expected %t, got %t", d.budget.ReactionUsed, d.out, got)
		}
	}
}

func TestCanUseMovement(t *testing.T) {
	// 30 feet = 6 tiles; can move if MovementUsed+1 <= 6
	data := []struct {
		move   types.DistanceFeet
		budget types.TurnBudget
		out    bool
	}{
		{30, types.TurnBudget{MovementUsed: 0}, true},
		{30, types.TurnBudget{MovementUsed: 5}, true},
		{30, types.TurnBudget{MovementUsed: 6}, false},
		{0, types.TurnBudget{MovementUsed: 0}, false},
	}
	for _, d := range data {
		a := actor(types.Stats{}, d.move, d.budget)
		if got := HasMovement(a); got != d.out {
			t.Errorf("CanUseMovement(move=%d, used=%d): expected %t, got %t",
				d.move, d.budget.MovementUsed, d.out, got)
		}
	}
}

func TestIsHostile(t *testing.T) {
	a := testutil.NewMockActor(1).WithGroups(faction.Goblin)
	b := testutil.NewMockActor(2).WithGroups(faction.Adventurer)
	if !IsHostile(a, b) {
		t.Error("expected goblin to be hostile to adventurer")
	}
}

func TestIsHostile_NotHostile(t *testing.T) {
	a := testutil.NewMockActor(1).WithGroups(faction.Adventurer)
	b := testutil.NewMockActor(2).WithGroups(faction.Adventurer)
	if IsHostile(a, b) {
		t.Error("expected adventurer not to be hostile to adventurer")
	}
}
