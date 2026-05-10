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

func TestSavingThrowBonus(t *testing.T) {
	data := []struct {
		name      string
		stats     types.Stats
		profs     types.Tags
		profBonus int
		stat      types.Stat
		want      int
	}{
		{"str no prof", types.Stats{Str: 14}, nil, 2, types.Strength, 2},
		{"str with prof", types.Stats{Str: 14}, types.Tags{types.SavingThrowStrength: true}, 2, types.Strength, 4},
		{"dex no prof", types.Stats{Dex: 8}, nil, 2, types.Dexterity, -1},
		{"dex with prof", types.Stats{Dex: 8}, types.Tags{types.SavingThrowDexterity: true}, 2, types.Dexterity, 1},
		{"con with prof", types.Stats{Con: 16}, types.Tags{types.SavingThrowConstitution: true}, 3, types.Constitution, 6},
		{"int no prof", types.Stats{Int: 10}, nil, 2, types.Intelligence, 0},
		{"wis with prof", types.Stats{Wis: 12}, types.Tags{types.SavingThrowWisdom: true}, 2, types.Wisdom, 3},
		{"cha no prof", types.Stats{Cha: 18}, nil, 4, types.Charisma, 4},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(d.stats, 30, types.TurnBudget{})
			a.WithProfBonus(d.profBonus).WithProfs(d.profs)
			if got := SavingThrowBonus(a, d.stat); got != d.want {
				t.Errorf("expected %d, got %d", d.want, got)
			}
		})
	}
}

func TestIsProficient(t *testing.T) {
	data := []struct {
		name  string
		prof  types.Tag
		profs types.Tags
		want  bool
	}{
		{"str true", types.SavingThrowStrength, types.Tags{types.SavingThrowStrength: true}, true},
		{"str false", types.SavingThrowStrength, nil, false},
		{"dex true", types.SavingThrowDexterity, types.Tags{types.SavingThrowDexterity: true}, true},
		{"con true", types.SavingThrowConstitution, types.Tags{types.SavingThrowConstitution: true}, true},
		{"int true", types.SavingThrowIntelligence, types.Tags{types.SavingThrowIntelligence: true}, true},
		{"wis true", types.SavingThrowWisdom, types.Tags{types.SavingThrowWisdom: true}, true},
		{"cha true", types.SavingThrowCharisma, types.Tags{types.SavingThrowCharisma: true}, true},
		{"unrelated tag", types.SavingThrowStrength, types.Tags{types.SavingThrowDexterity: true}, false},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			a := actor(types.Stats{}, 30, types.TurnBudget{})
			a.WithProfs(d.profs)
			if got := IsProficient(a, d.prof); got != d.want {
				t.Errorf("expected %t, got %t", d.want, got)
			}
		})
	}
}
