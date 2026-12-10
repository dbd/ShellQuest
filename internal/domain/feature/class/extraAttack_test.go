package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newExtraAttack() *ExtraAttack {
	return NewExtraAttack(feature.Ctx{ClassKey: types.ClassFighter}).(*ExtraAttack)
}

// attacksTaken is a turn context with n Attack actions taken.
func attacksTaken(n int) *hooks.TurnCtx {
	b := types.TurnBudget{}
	for range n {
		b.ActionsUsed = append(b.ActionsUsed, types.ActionAttack)
	}
	return &hooks.TurnCtx{Budget: b}
}

func TestExtraAttack_Accessors(t *testing.T) {
	f := newExtraAttack()
	if f.Type() != types.FeatureExtraAttack {
		t.Errorf("Type: want FeatureExtraAttack, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: want non-zero")
	}
	if f.Name() != "Extra Attack" {
		t.Errorf("Name: want %q, got %q", "Extra Attack", f.Name())
	}
	if f.ClassKey() != types.ClassFighter {
		t.Errorf("ClassKey: want ClassFighter, got %v", f.ClassKey())
	}
	if f.Cost() != types.CostFree {
		t.Errorf("Cost: want CostFree, got %v", f.Cost())
	}
}

// TestExtraAttack_ModifyActionUsage: no cover before an Attack action; one
// extra attack per Attack action taken; never for another action.
func TestExtraAttack_ModifyActionUsage(t *testing.T) {
	f := newExtraAttack()
	if f.ModifyActionUsage(attacksTaken(0), types.ActionAttack) {
		t.Error("before an Attack action: want no cover")
	}
	if !f.ModifyActionUsage(attacksTaken(1), types.ActionAttack) {
		t.Error("after an Attack action: want a cover")
	}
	if f.ModifyActionUsage(attacksTaken(1), types.ActionCast) {
		t.Error("another action: want no cover")
	}

	f.Use(&hooks.UseCtx{})
	if f.used != 1 {
		t.Fatalf("Use: want used 1, got %d", f.used)
	}
	if f.ModifyActionUsage(attacksTaken(1), types.ActionAttack) {
		t.Error("extra attack made: want no cover")
	}
	if !f.ModifyActionUsage(attacksTaken(2), types.ActionAttack) {
		t.Error("second Attack action (Action Surge): want another cover")
	}
}

// TestExtraAttack_OnEvent_ResetsOnOwnersTurn: the count resets when the
// owner's turn starts, and not on another actor's turn or another event.
func TestExtraAttack_OnEvent_ResetsOnOwnersTurn(t *testing.T) {
	owner := testutil.NewMockActor(1)
	f := newExtraAttack()
	f.used = 1

	for _, ev := range []events.Event{events.TurnStarted{ActorID: 2}, events.TurnEnded{ActorID: 1}} {
		if out := f.OnEvent(&hooks.EventCtx{Event: ev, Owner: owner}); out != nil || f.used != 1 {
			t.Errorf("%T: want no reset and no events, got used %d, %v", ev, f.used, out)
		}
	}
	if out := f.OnEvent(&hooks.EventCtx{Event: events.TurnStarted{ActorID: 1}, Owner: owner}); out != nil || f.used != 0 {
		t.Errorf("owner's TurnStarted: want used reset to 0 and no events, got used %d, %v", f.used, out)
	}
}

// TestExtraAttack_ToParams: id, class and used round-trip through params.
func TestExtraAttack_ToParams(t *testing.T) {
	f := newExtraAttack()
	f.used = 2
	params := map[string]any{}
	for k, p := range f.ToParams() {
		params[k] = p.Get()
	}

	g := newExtraAttack()
	types.ApplyParams(g.ToParams(), params)
	if g.id != f.id || g.classKey != f.classKey || g.used != 2 {
		t.Errorf("want %+v, got %+v", f, g)
	}
}
