package roll_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// --- Context setters ---

func TestContext_Setters(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(types.RollTypeAttack, rng)

	ctx.SetAdvantage()
	if !ctx.Advantage {
		t.Error("SetAdvantage: expected true")
	}

	ctx.SetDisadvantage()
	if !ctx.Disadvantage {
		t.Error("SetDisadvantage: expected true")
	}

	ctx.AddFlatBonus(5)
	if ctx.FlatBonus != 5 {
		t.Errorf("AddFlatBonus: expected 5, got %d", ctx.FlatBonus)
	}
	ctx.AddFlatBonus(3)
	if ctx.FlatBonus != 8 {
		t.Errorf("AddFlatBonus accumulates: expected 8, got %d", ctx.FlatBonus)
	}

	ctx.RawRoll = 15
	if got := ctx.GetRawRoll(); got != 15 {
		t.Errorf("GetRawRoll: expected 15, got %d", got)
	}

	ctx.IsCancelled()
	if !ctx.Cancel {
		t.Error("IsCancelled: expected Cancel=true")
	}
}

// --- roll.NewContext ---

func TestNewContext_Defaults(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	if ctx.Type != types.RollTypeAttack {
		t.Errorf("expected TypeAttack, got %d", ctx.Type)
	}
	if ctx.Tags == nil {
		t.Error("expected non-nil Tags")
	}
	if ctx.BonusDice == nil {
		t.Error("expected non-nil BonusDice")
	}
}

// --- ExecuteD20 ---

func TestExecuteD20_Cancelled(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.Cancel = true
	ctx.RollD20()
	if ctx.Success {
		t.Error("expected no success on cancelled roll")
	}
	if ctx.RawRoll != 0 {
		t.Errorf("expected RawRoll=0 on cancelled roll, got %d", ctx.RawRoll)
	}
}

func TestExecuteD20_Normal(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 12}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.StatModifier = 3
	ctx.DC = 14
	ctx.RollD20()
	if ctx.RawRoll != 12 {
		t.Errorf("expected RawRoll=12, got %d", ctx.RawRoll)
	}
	if ctx.Total != 15 { // 12+3
		t.Errorf("expected Total=15, got %d", ctx.Total)
	}
	if !ctx.Success {
		t.Error("expected success (15 >= 14)")
	}
}

func TestExecuteD20_Normal_WithBonusDice(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	// Manually add bonus dice results to cover sumSlice loop body
	ctx.BonusDice = []int{3, 2}
	ctx.RollD20()
	// Total = 10 + 0 (StatMod) + 0 (FlatBonus) + 3 + 2 = 15; BonusDice result = 5
	if ctx.BonusRolled != 5 {
		t.Errorf("bonus dice: expected 5, got %d", ctx.BonusDice)
	}
	if ctx.Total != 15 {
		t.Errorf("total: expected 15, got %d", ctx.Total)
	}
}

func TestExecuteD20_Natural20(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 20}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.RollD20()
	if !ctx.Natural20 {
		t.Error("expected Natural20")
	}
}

func TestExecuteD20_Natural1(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 1}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.RollD20()
	if !ctx.Natural1 {
		t.Error("expected Natural1")
	}
}

func TestExecuteD20_Advantage_PicksHigher(t *testing.T) {
	// First roll=10, second roll=15 → should pick 15
	rng := &testutil.SeqRNG{Vals: []int{10, 15}}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.SetAdvantage()
	ctx.RollD20()
	if ctx.RawRoll != 15 {
		t.Errorf("advantage: expected RawRoll=15, got %d", ctx.RawRoll)
	}
}

func TestExecuteD20_Advantage_KeepsFirst(t *testing.T) {
	// First roll=15, second roll=10 → keeps first (15)
	rng := &testutil.SeqRNG{Vals: []int{15, 10}}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.SetAdvantage()
	ctx.RollD20()
	if ctx.RawRoll != 15 {
		t.Errorf("advantage (keep first): expected RawRoll=15, got %d", ctx.RawRoll)
	}
}

func TestExecuteD20_Disadvantage_PicksLower(t *testing.T) {
	// First roll=15, second roll=10 → should pick 10
	rng := &testutil.SeqRNG{Vals: []int{15, 10}}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.SetDisadvantage()
	ctx.RollD20()
	if ctx.RawRoll != 10 {
		t.Errorf("disadvantage: expected RawRoll=10, got %d", ctx.RawRoll)
	}
}

func TestExecuteD20_BothAdvantageCancelOut(t *testing.T) {
	// advantage and disadvantage together: neither branch runs
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.SetAdvantage()
	ctx.SetDisadvantage()
	ctx.RollD20()
	if ctx.RawRoll != 10 {
		t.Errorf("expected RawRoll=10, got %d", ctx.RawRoll)
	}
}

// --- Initiative ---

func TestInitiative(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1, BaseStats: types.Stats{Dex: 14}} // +2 modifier
	rng := testutil.FixedRNGVal{Val: 10}
	got := roll.Initiative(actor, rng)
	if got != 12 { // 10 + 2
		t.Errorf("expected 12, got %d", got)
	}
}

// --- RollD20 hooks ---

func TestRollD20_Hooks(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.DC = 5

	var called [3]bool
	ctx.BeforeHooks = append(ctx.BeforeHooks, func(_ *roll.Context) { called[0] = true })
	ctx.ModifyHooks = append(ctx.ModifyHooks, func(_ *roll.Context) { called[1] = true })
	ctx.AfterHooks = append(ctx.AfterHooks, func(_ *roll.Context) { called[2] = true })

	ctx.RollD20()

	for i, c := range called {
		if !c {
			t.Errorf("hook[%d]: expected to be called", i)
		}
	}
}

// --- RollType / Reroll ---

func TestContext_RollType(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(types.RollTypeSavingThrow, rng)
	if got := ctx.RollType(); got != types.RollTypeSavingThrow {
		t.Errorf("RollType: expected RollTypeSavingThrow, got %v", got)
	}
}

func TestContext_Reroll(t *testing.T) {
	rng := testutil.FixedRNGVal{Val: 15}
	ctx := roll.NewContext(types.RollTypeAttack, rng)
	ctx.DC = 10
	ctx.Reroll()
	if !ctx.Rerolled {
		t.Error("Reroll: expected Rerolled=true")
	}
	if ctx.RawRoll != 15 {
		t.Errorf("Reroll: expected RawRoll=15, got %d", ctx.RawRoll)
	}
}

// --- SortedInititiave ---

func TestSortedInititiave_Order(t *testing.T) {
	// actor A: Dex 20 → modifier +5 → 15
	// actor B: Dex 10 → modifier +0 → 10
	a := &testutil.Actor{ActorID: 1, BaseStats: types.Stats{Dex: 20}}
	b := &testutil.Actor{ActorID: 2, BaseStats: types.Stats{Dex: 10}}
	rng := testutil.FixedRNGVal{Val: 10}
	order := roll.SortedInititiave([]roll.InitiativeRoller{b, a}, rng)
	if len(order) != 2 {
		t.Fatalf("expected 2, got %d", len(order))
	}
	if order[0] != 1 {
		t.Errorf("expected actor 1 first (higher initiative), got %d", order[0])
	}
}

func TestContext_Snapshot_Independent(t *testing.T) {
	ctx := roll.NewContext(types.RollTypeAttack, testutil.FixedRNGVal{Val: 12})
	ctx.Tags.Add(types.AttackWeapon)
	ctx.BonusDice = append(ctx.BonusDice, 3)
	ctx.RollD20()

	snap := ctx.Snapshot()
	if snap.Total != ctx.Total || snap.RawRoll != 12 {
		t.Fatalf("snapshot: want Total %d RawRoll 12, got Total %d RawRoll %d", ctx.Total, snap.Total, snap.RawRoll)
	}

	ctx.Tags.Add(types.AttackSpell)
	ctx.BonusDice[0] = 99
	ctx.BonusDice = append(ctx.BonusDice, 4)
	ctx.Total = 0

	if snap.Tags.Has(types.AttackSpell) {
		t.Error("snapshot Tags changed with the live context")
	}
	if !snap.Tags.Has(types.AttackWeapon) {
		t.Error("snapshot lost its own tag")
	}
	if len(snap.BonusDice) != 1 || snap.BonusDice[0] != 3 {
		t.Errorf("snapshot BonusDice changed with the live context: %v", snap.BonusDice)
	}
	if snap.Total == 0 {
		t.Error("snapshot Total changed with the live context")
	}
}
