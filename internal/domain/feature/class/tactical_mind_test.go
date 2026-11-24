package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newTacticalMind() *TacticalMind {
	return NewTacticalMind(feature.Ctx{ClassKey: types.ClassFighter}).(*TacticalMind)
}

func TestTacticalMind_Accessors(t *testing.T) {
	f := newTacticalMind()
	if f.Type() != types.FeatureTacticalMind {
		t.Errorf("Type: want FeatureTacticalMind, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: want non-zero")
	}
	if f.Name() != "Tactical Mind" {
		t.Errorf("Name: want %q, got %q", "Tactical Mind", f.Name())
	}
	if f.ClassKey() != types.ClassFighter {
		t.Errorf("ClassKey: want ClassFighter, got %v", f.ClassKey())
	}
}

func TestTacticalMind_ToParams(t *testing.T) {
	f := newTacticalMind()
	p := f.ToParams()
	for _, key := range []string{"id", "class", "actorID"} {
		if _, ok := p[key]; !ok {
			t.Errorf("ToParams: missing key %q", key)
		}
	}
}

func TestTacticalMind_Use(t *testing.T) {
	f := newTacticalMind()
	a := testutil.NewMockActor(1)
	a.WithResource(types.ResourceSecondWind, types.Resource{Uses: 2, Used: 0})

	f.Use(&hooks.UseCtx{Actor: a})

	r := a.GetResource(types.ResourceSecondWind)
	if r.Used != 1 {
		t.Errorf("Use: want Used=1, got %d", r.Used)
	}
}

// setActorID sets TacticalMind's unexported actorID via its own ToParams setter.
func setActorID(f *TacticalMind, id types.ActorID) {
	f.ToParams()["actorID"].Set(uint64(id))
}

// fireAfterRoll runs the AfterRoll closure and returns a snapshot of whether
// a reroll occurred and how many uses were consumed.
func fireAfterRoll(f *TacticalMind, a *testutil.Actor, p *testutil.Prompter, rctx *roll.Context) {
	hookCtx := &hooks.RollContext{Actor: a, Prompter: p}
	f.AfterRoll(hookCtx)(rctx)
}

func TestTacticalMind_AfterRoll_WrongActor(t *testing.T) {
	f := newTacticalMind()
	setActorID(f, 99)

	a := testutil.NewMockActor(1) // actor 1 ≠ tracked actor 99
	a.WithResource(types.ResourceSecondWind, types.Resource{Uses: 2, Used: 0})

	rctx := roll.NewContext(types.RollTypeAbilityCheck, rand.NewFixed(5))
	rctx.RollerID = 1
	rctx.DC = 12
	rctx.Success = false

	fireAfterRoll(f, a, testutil.NewPrompter().WithYes(true), rctx)

	if rctx.Rerolled {
		t.Error("AfterRoll: wrong actor should not trigger reroll")
	}
}

func TestTacticalMind_AfterRoll_AlreadyRerolled(t *testing.T) {
	f := newTacticalMind()
	setActorID(f, 1)

	a := testutil.NewMockActor(1)
	a.WithResource(types.ResourceSecondWind, types.Resource{Uses: 2, Used: 0})

	rctx := roll.NewContext(types.RollTypeAbilityCheck, rand.NewFixed(5))
	rctx.RollerID = 1
	rctx.DC = 12
	rctx.RerolledTrigger = string(types.FeatureTacticalMind)
	rctx.Success = false

	fireAfterRoll(f, a, testutil.NewPrompter().WithYes(true), rctx)

	if rctx.Rerolled {
		t.Error("AfterRoll: should not reroll when TacticalMind already rerolled")
	}
}

func TestTacticalMind_AfterRoll_NoUses(t *testing.T) {
	f := newTacticalMind()
	setActorID(f, 1)

	a := testutil.NewMockActor(1)
	a.WithResource(types.ResourceSecondWind, types.Resource{Uses: 1, Used: 1}) // exhausted

	rctx := roll.NewContext(types.RollTypeAbilityCheck, rand.NewFixed(5))
	rctx.RollerID = 1
	rctx.DC = 12
	rctx.Success = false

	fireAfterRoll(f, a, testutil.NewPrompter().WithYes(true), rctx)

	if rctx.Rerolled {
		t.Error("AfterRoll: should not reroll when no uses remain")
	}
}

func TestTacticalMind_AfterRoll_Success(t *testing.T) {
	f := newTacticalMind()
	setActorID(f, 1)

	a := testutil.NewMockActor(1)
	a.WithResource(types.ResourceSecondWind, types.Resource{Uses: 2, Used: 0})

	rctx := roll.NewContext(types.RollTypeAbilityCheck, rand.NewFixed(15))
	rctx.RollerID = 1
	rctx.DC = 12
	rctx.Success = true // already succeeded → no reroll

	fireAfterRoll(f, a, testutil.NewPrompter().WithYes(true), rctx)

	if rctx.Rerolled {
		t.Error("AfterRoll: should not reroll on success")
	}
	if r := a.GetResource(types.ResourceSecondWind); r.Used != 0 {
		t.Errorf("AfterRoll: want Used=0 on success, got %d", r.Used)
	}
}

func TestTacticalMind_AfterRoll_FailDeclined(t *testing.T) {
	f := newTacticalMind()
	setActorID(f, 1)

	a := testutil.NewMockActor(1)
	a.WithResource(types.ResourceSecondWind, types.Resource{Uses: 2, Used: 0})

	rctx := roll.NewContext(types.RollTypeAbilityCheck, rand.NewFixed(15))
	rctx.RollerID = 1
	rctx.DC = 12
	rctx.Success = false

	fireAfterRoll(f, a, testutil.NewPrompter().WithYes(false), rctx) // player declines

	if r := a.GetResource(types.ResourceSecondWind); r.Used != 0 {
		t.Errorf("AfterRoll: want Used=0 when declined, got %d", r.Used)
	}
}

func TestTacticalMind_AfterRoll_FailAcceptedSuccess(t *testing.T) {
	f := newTacticalMind()
	setActorID(f, 1)

	a := testutil.NewMockActor(1)
	a.WithResource(types.ResourceSecondWind, types.Resource{Uses: 2, Used: 0})

	// RNG returns 15 → Total=15 >= DC=12 → reroll succeeds → resource consumed
	rctx := roll.NewContext(types.RollTypeAbilityCheck, rand.NewFixed(15))
	rctx.RollerID = 1
	rctx.DC = 12
	rctx.Success = false

	fireAfterRoll(f, a, testutil.NewPrompter().WithYes(true), rctx)

	if !rctx.Rerolled {
		t.Error("AfterRoll: want Rerolled=true after acceptance")
	}
	if r := a.GetResource(types.ResourceSecondWind); r.Used != 1 {
		t.Errorf("AfterRoll: want Used=1 after successful reroll, got %d", r.Used)
	}
}
