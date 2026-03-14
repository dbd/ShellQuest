package roll_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// --- roll.Type ---

func TestRollType_String(t *testing.T) {
	data := []struct {
		in  roll.Type
		out string
	}{
		{roll.TypeAbilityCheck, "Ability Check"},
		{roll.TypeAttack, "Attack"},
		{roll.TypeSavingThrow, "Saving Throw"},
		{roll.TypeSkillCheck, "Skill Check"},
		{roll.TypeInitiative, "Initiative"},
		{roll.Type(99), "Unknown"},
	}
	for _, d := range data {
		if got := d.in.String(); got != d.out {
			t.Errorf("Type(%d).String(): expected %q, got %q", d.in, d.out, got)
		}
	}
}

// --- AutoDecider ---

func TestAutoDecider_ShouldReroll(t *testing.T) {
	d := roll.AutoDecider{}
	if !d.ShouldReroll("any reason") {
		t.Error("expected true")
	}
}

// --- Context setters ---

func TestContext_Setters(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)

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

	ctx.SetForceReroll()
	if !ctx.ForceReroll {
		t.Error("SetForceReroll: expected true")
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
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	if ctx.Actor.ID() != 1 {
		t.Errorf("expected actor ID 1, got %d", ctx.Actor.ID())
	}
	if ctx.Type != roll.TypeAttack {
		t.Errorf("expected TypeAttack, got %d", ctx.Type)
	}
	if ctx.Tags == nil {
		t.Error("expected non-nil Tags")
	}
	if ctx.BonusDice == nil {
		t.Error("expected non-nil BonusDice")
	}
}

func TestNewContextWithDecider(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	decider := roll.AutoDecider{}
	ctx := roll.NewContextWithDecider(actor, roll.TypeAttack, rng, decider)
	if ctx.Decider == nil {
		t.Error("expected non-nil Decider")
	}
}

// --- Result methods ---

func TestResult_Methods(t *testing.T) {
	r := &roll.Result{Total: 17, Natural1: false, Natural20: true}
	if r.TotalRoll() != 17 {
		t.Errorf("TotalRoll: expected 17, got %d", r.TotalRoll())
	}
	if r.IsNatural1() {
		t.Error("IsNatural1: expected false")
	}
	if !r.IsNatural20() {
		t.Error("IsNatural20: expected true")
	}
}

// --- ExecuteD20 ---

func TestExecuteD20_Cancelled(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	ctx.Cancel = true
	r := roll.ExecuteD20(ctx)
	if r.Success {
		t.Error("expected no success on cancelled roll")
	}
	if r.RawRoll != 0 {
		t.Errorf("expected RawRoll=0 on cancelled roll, got %d", r.RawRoll)
	}
}

func TestExecuteD20_Normal(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 12}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	ctx.StatModifier = 3
	ctx.DC = 14
	r := roll.ExecuteD20(ctx)
	if r.RawRoll != 12 {
		t.Errorf("expected RawRoll=12, got %d", r.RawRoll)
	}
	if r.Total != 15 { // 12+3
		t.Errorf("expected Total=15, got %d", r.Total)
	}
	if !r.Success {
		t.Error("expected success (15 >= 14)")
	}
}

func TestExecuteD20_Normal_WithBonusDice(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	// Manually add bonus dice results to cover sumSlice loop body
	ctx.BonusDice = []int{3, 2}
	r := roll.ExecuteD20(ctx)
	// Total = 10 + 0 (StatMod) + 0 (FlatBonus) + 3 + 2 = 15; BonusDice result = 5
	if r.BonusDice != 5 {
		t.Errorf("bonus dice: expected 5, got %d", r.BonusDice)
	}
	if r.Total != 15 {
		t.Errorf("total: expected 15, got %d", r.Total)
	}
}

func TestExecuteD20_Natural20(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 20}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	r := roll.ExecuteD20(ctx)
	if !r.Natural20 {
		t.Error("expected Natural20")
	}
}

func TestExecuteD20_Natural1(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 1}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	r := roll.ExecuteD20(ctx)
	if !r.Natural1 {
		t.Error("expected Natural1")
	}
}

func TestExecuteD20_ForceReroll(t *testing.T) {
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	ctx.ForceReroll = true
	r := roll.ExecuteD20(ctx)
	if !r.Rerolled {
		t.Error("expected Rerolled=true")
	}
}

func TestExecuteD20_Advantage_PicksHigher(t *testing.T) {
	// First roll=10, second roll=15 → should pick 15
	actor := &testutil.Actor{ActorID: 1}
	rng := &testutil.SeqRNG{Vals: []int{10, 15}}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	ctx.SetAdvantage()
	r := roll.ExecuteD20(ctx)
	if r.RawRoll != 15 {
		t.Errorf("advantage: expected RawRoll=15, got %d", r.RawRoll)
	}
}

func TestExecuteD20_Advantage_KeepsFirst(t *testing.T) {
	// First roll=15, second roll=10 → keeps first (15)
	actor := &testutil.Actor{ActorID: 1}
	rng := &testutil.SeqRNG{Vals: []int{15, 10}}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	ctx.SetAdvantage()
	r := roll.ExecuteD20(ctx)
	if r.RawRoll != 15 {
		t.Errorf("advantage (keep first): expected RawRoll=15, got %d", r.RawRoll)
	}
}

func TestExecuteD20_Disadvantage_PicksLower(t *testing.T) {
	// First roll=15, second roll=10 → should pick 10
	actor := &testutil.Actor{ActorID: 1}
	rng := &testutil.SeqRNG{Vals: []int{15, 10}}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	ctx.SetDisadvantage()
	r := roll.ExecuteD20(ctx)
	if r.RawRoll != 10 {
		t.Errorf("disadvantage: expected RawRoll=10, got %d", r.RawRoll)
	}
}

func TestExecuteD20_BothAdvantageCancelOut(t *testing.T) {
	// advantage and disadvantage together: neither branch runs
	actor := &testutil.Actor{ActorID: 1}
	rng := testutil.FixedRNGVal{Val: 10}
	ctx := roll.NewContext(actor, roll.TypeAttack, rng)
	ctx.SetAdvantage()
	ctx.SetDisadvantage()
	r := roll.ExecuteD20(ctx)
	if r.RawRoll != 10 {
		t.Errorf("expected RawRoll=10, got %d", r.RawRoll)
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
