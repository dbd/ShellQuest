package roll

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// --- Context setters ---

func TestContext_Setters(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := NewContext(actor, types.RollTypeAttack, rng)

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

// --- NewContext ---

func TestNewContext_Defaults(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
	if ctx.Actor.ID() != 1 {
		t.Errorf("expected actor ID 1, got %d", ctx.Actor.ID())
	}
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
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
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
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 12}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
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
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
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
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 20}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
	ctx.RollD20()
	if !ctx.Natural20 {
		t.Error("expected Natural20")
	}
}

func TestExecuteD20_Natural1(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 1}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
	ctx.RollD20()
	if !ctx.Natural1 {
		t.Error("expected Natural1")
	}
}

func TestExecuteD20_ForceReroll(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
	ctx.ForceReroll = true
	ctx.RollD20()
	if !ctx.Rerolled {
		t.Error("expected Rerolled=true")
	}
}

func TestExecuteD20_Advantage_PicksHigher(t *testing.T) {
	// First roll=10, second roll=15 → should pick 15
	actor := &testutil.Actor{ActorID: 1}
	rng := &testutil.SeqRNG{Vals: []int{10, 15}}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
	ctx.SetAdvantage()
	ctx.RollD20()
	if ctx.RawRoll != 15 {
		t.Errorf("advantage: expected RawRoll=15, got %d", ctx.RawRoll)
	}
}

func TestExecuteD20_Advantage_KeepsFirst(t *testing.T) {
	// First roll=15, second roll=10 → keeps first (15)
	actor := &testutil.Actor{ActorID: 1}
	rng := &testutil.SeqRNG{Vals: []int{15, 10}}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
	ctx.SetAdvantage()
	ctx.RollD20()
	if ctx.RawRoll != 15 {
		t.Errorf("advantage (keep first): expected RawRoll=15, got %d", ctx.RawRoll)
	}
}

func TestExecuteD20_Disadvantage_PicksLower(t *testing.T) {
	// First roll=15, second roll=10 → should pick 10
	actor := &testutil.Actor{ActorID: 1}
	rng := &testutil.SeqRNG{Vals: []int{15, 10}}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
	ctx.SetDisadvantage()
	ctx.RollD20()
	if ctx.RawRoll != 10 {
		t.Errorf("disadvantage: expected RawRoll=10, got %d", ctx.RawRoll)
	}
}

func TestExecuteD20_BothAdvantageCancelOut(t *testing.T) {
	// advantage and disadvantage together: neither branch runs
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := NewContext(actor, types.RollTypeAttack, rng)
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
	got := Initiative(actor, rng)
	if got != 12 { // 10 + 2
		t.Errorf("expected 12, got %d", got)
	}
}

// --- SortedInititiave ---

func TestSortedInititiave_Order(t *testing.T) {
	// actor A: Dex 20 → modifier +5 → 15
	// actor B: Dex 10 → modifier +0 → 10
	a := &testutil.Actor{ActorID: 1, BaseStats: types.Stats{Dex: 20}}
	b := &testutil.Actor{ActorID: 2, BaseStats: types.Stats{Dex: 10}}
	rng := testutil.FixedRNGVal{Val: 10}
	order := SortedInititiave([]InitiativeRoller{b, a}, rng)
	if len(order) != 2 {
		t.Fatalf("expected 2, got %d", len(order))
	}
	if order[0] != 1 {
		t.Errorf("expected actor 1 first (higher initiative), got %d", order[0])
	}
}
