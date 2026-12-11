package feature_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// dashSpeed is the tiles of movement for the 30-foot test actor.
const dashSpeed = 6

// dashCtx is a turn for a 30-foot actor that has moved moved tiles.
func dashCtx(moved types.DistanceTiles) *hooks.TurnCtx {
	return &hooks.TurnCtx{
		Actor:  testutil.NewMockActor(1).WithMovement(30),
		Budget: types.TurnBudget{MovementUsed: moved},
	}
}

// activated is a Dash that has been activated, as the reducer does it.
func activated() *feature.Dash {
	d := feature.NewDash()
	d.Use(&hooks.UseCtx{})
	return d
}

// covered uses d until it stops covering, up to limit tiles, and returns the
// tiles it covered.
func covered(d *feature.Dash, ctx *hooks.TurnCtx, limit int) int {
	n := 0
	for n < limit && d.ModifyMovementUsage(ctx) {
		d.Use(&hooks.UseCtx{})
		n++
	}
	return n
}

// TestDash_ModifyMovementUsage: no cover before activation or with base
// movement left; once activated with base movement spent, it covers speed
// tiles and stops.
func TestDash_ModifyMovementUsage(t *testing.T) {
	if feature.NewDash().ModifyMovementUsage(dashCtx(dashSpeed)) {
		t.Error("not activated: want no cover")
	}
	if activated().ModifyMovementUsage(dashCtx(dashSpeed - 1)) {
		t.Error("base movement left: want no cover")
	}
	if got := covered(activated(), dashCtx(dashSpeed), 100); got != dashSpeed {
		t.Errorf("activated: want %d tiles covered, got %d", dashSpeed, got)
	}
}

// TestDash_CanActivate: Dash can be activated once a turn.
func TestDash_CanActivate(t *testing.T) {
	if err := feature.NewDash().CanActivate(&hooks.ActivationCtx{}); err != nil {
		t.Errorf("not activated: want allowed, got %v", err)
	}
	if err := activated().CanActivate(&hooks.ActivationCtx{}); err == nil {
		t.Error("already activated: want a second activation refused")
	}
}

// TestDash_OnEvent_ResetsOnOwnersTurn: Dash resets when the owner's turn
// starts, and not on another actor's turn.
func TestDash_OnEvent_ResetsOnOwnersTurn(t *testing.T) {
	owner := testutil.NewMockActor(1)
	d := activated()
	ctx := dashCtx(dashSpeed)
	covered(d, ctx, 100)

	if out := d.OnEvent(&hooks.EventCtx{Event: events.TurnStarted{ActorID: 2}, Owner: owner}); out != nil || d.CanActivate(&hooks.ActivationCtx{}) == nil {
		t.Errorf("another actor's turn: want no reset and no events, got %v", out)
	}
	if out := d.OnEvent(&hooks.EventCtx{Event: events.TurnStarted{ActorID: 1}, Owner: owner}); out != nil {
		t.Errorf("owner's turn: want no events, got %v", out)
	}
	if d.ModifyMovementUsage(ctx) || d.CanActivate(&hooks.ActivationCtx{}) != nil {
		t.Error("owner's turn: want Dash reset to not activated")
	}
	d.Use(&hooks.UseCtx{})
	if got := covered(d, ctx, 100); got != dashSpeed {
		t.Errorf("owner's turn: want the covered count reset, got %d tiles covered", got)
	}
}

// TestDash_ToParams: id, activated and used round-trip through params.
func TestDash_ToParams(t *testing.T) {
	d := activated()
	ctx := dashCtx(dashSpeed)
	covered(d, ctx, dashSpeed-1)
	params := map[string]any{}
	for k, p := range d.ToParams() {
		params[k] = p.Get()
	}

	loaded := &feature.Dash{}
	types.ApplyParams(loaded.ToParams(), params)
	if loaded.ID() != d.ID() {
		t.Errorf("id: want %d, got %d", d.ID(), loaded.ID())
	}
	if got := covered(loaded, ctx, 100); got != 1 {
		t.Errorf("activated and used: want 1 tile left to cover, got %d", got)
	}
}
