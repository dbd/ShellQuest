package species

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

type fixedRNG struct{ val int }

func (r fixedRNG) Roll(sides int) int { return r.val }

func TestLucky_Identity(t *testing.T) {
	lucky := NewLucky(feature.Ctx{}).(*Lucky)

	if lucky.Type() != types.FeatureLucky {
		t.Errorf("Type: expected FeatureLucky, got %v", lucky.Type())
	}
	if lucky.Name() != "Lucky" {
		t.Errorf("Name: expected Lucky, got %q", lucky.Name())
	}
	if lucky.ID() == 0 {
		t.Error("ID: expected non-zero instance ID")
	}
}

func TestLucky_AfterRoll_Nat1_RerollAccepted(t *testing.T) {
	lucky := NewLucky(feature.Ctx{}).(*Lucky)
	lucky.actorID = 1

	rctx := &roll.Context{RollOutcome: types.RollOutcome{RawRoll: 1, RollerID: 1}, Rng: fixedRNG{val: 15}}
	hctx := hooks.RollContext{
		RollCtx:  rctx,
		Prompter: testutil.NewPrompter().WithYes(true),
		Actor:    testutil.NewMockActor(1),
	}
	lucky.AfterRoll(&hctx)(rctx)

	if !rctx.Rerolled {
		t.Error("expected Rerolled=true after nat 1 with accepted reroll")
	}
	if rctx.RerolledTrigger != string(lucky.Type()) {
		t.Errorf("RerolledTrigger: expected Lucky, got %q", rctx.RerolledTrigger)
	}
}

func TestLucky_AfterRoll_Nat1_RerollDeclined(t *testing.T) {
	lucky := NewLucky(feature.Ctx{}).(*Lucky)
	lucky.actorID = 1

	rctx := &roll.Context{RollOutcome: types.RollOutcome{RawRoll: 1, RollerID: 1}, Rng: fixedRNG{val: 15}}
	hctx := hooks.RollContext{
		RollCtx:  rctx,
		Prompter: testutil.NewPrompter().WithYes(false),
		Actor:    testutil.NewMockActor(1),
	}
	lucky.AfterRoll(&hctx)(rctx)

	if rctx.Rerolled {
		t.Error("expected Rerolled=false when reroll declined")
	}
}

func TestLucky_AfterRoll_NotNat1(t *testing.T) {
	lucky := NewLucky(feature.Ctx{}).(*Lucky)
	lucky.actorID = 1

	rctx := &roll.Context{RollOutcome: types.RollOutcome{RawRoll: 10, RollerID: 1}, Rng: fixedRNG{val: 15}}
	hctx := hooks.RollContext{
		RollCtx:  rctx,
		Prompter: testutil.NewPrompter().WithYes(false),
		Actor:    testutil.NewMockActor(1),
	}
	lucky.AfterRoll(&hctx)(rctx)

	if rctx.Rerolled {
		t.Error("expected no reroll on non-nat-1 roll")
	}
}
