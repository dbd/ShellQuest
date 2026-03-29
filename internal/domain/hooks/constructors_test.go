package hooks_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func TestNewActionCtx(t *testing.T) {
	a := &testutil.Actor{ActorID: 1}
	ctx := hooks.NewActionCtx(a, types.ActionAttack)
	if ctx.Actor.ID() != 1 {
		t.Errorf("actor ID: expected 1, got %d", ctx.Actor.ID())
	}
	if ctx.Type != types.ActionAttack {
		t.Errorf("type: expected ActionAttack, got %v", ctx.Type)
	}
	if ctx.Tags == nil {
		t.Error("tags: expected non-nil map")
	}
}

func TestNewAttackCtx(t *testing.T) {
	attacker := &testutil.Actor{ActorID: 1}
	defender := &testutil.Actor{ActorID: 2}
	ctx := hooks.NewAttackCtx(attacker, defender, testutil.FixedRNG{})
	if ctx.Attacker.ID() != 1 {
		t.Errorf("attacker ID: expected 1, got %d", ctx.Attacker.ID())
	}
	if ctx.Defender.ID() != 2 {
		t.Errorf("defender ID: expected 2, got %d", ctx.Defender.ID())
	}
	if ctx.Tags == nil {
		t.Error("tags: expected non-nil map")
	}
	if ctx.Data == nil {
		t.Error("data: expected non-nil map")
	}
}

func TestNewDamageCtx(t *testing.T) {
	attacker := &testutil.Actor{ActorID: 1}
	defender := &testutil.Actor{ActorID: 2}
	ctx := hooks.NewDamageCtx(attacker, defender, 10, testutil.FixedRNG{})
	if ctx.BaseDamage != 10 {
		t.Errorf("base damage: expected 10, got %d", ctx.BaseDamage)
	}
	if ctx.Damage != 0 {
		t.Errorf("damage: expected 0 (dice rolls accumulate here), got %d", ctx.Damage)
	}
	if ctx.Tags == nil {
		t.Error("tags: expected non-nil map")
	}
	if ctx.Data == nil {
		t.Error("data: expected non-nil map")
	}
}

func TestNewDamageCtxFromAttack(t *testing.T) {
	attacker := &testutil.Actor{ActorID: 1}
	defender := &testutil.Actor{ActorID: 2}
	attackCtx := hooks.NewAttackCtx(attacker, defender, testutil.FixedRNG{})
	attackCtx.Advantage = true
	attackCtx.Natural20 = true
	attackCtx.Data["key"] = "val"

	dmgCtx := hooks.NewDamageCtxFromAttack(attackCtx, 5)
	if dmgCtx.BaseDamage != 5 {
		t.Errorf("base damage: expected 5, got %d", dmgCtx.BaseDamage)
	}
	if !dmgCtx.Advantage {
		t.Error("advantage: expected true")
	}
	if !dmgCtx.Natural20 {
		t.Error("natural20: expected true")
	}
	if dmgCtx.Data["key"] != "val" {
		t.Error("data: expected key propagated from attack ctx")
	}
}

func TestNewTurnCtx(t *testing.T) {
	a := &testutil.Actor{ActorID: 3, BaseMoveSpd: 30}
	ctx := hooks.NewTurnCtx(a, 2)
	if ctx.Actor.ID() != 3 {
		t.Errorf("actor ID: expected 3, got %d", ctx.Actor.ID())
	}
	if ctx.Turn != 2 {
		t.Errorf("turn: expected 2, got %d", ctx.Turn)
	}
	// 30 feet = 6 tiles (5 feet per tile)
	if ctx.MovePoints != types.ToTiles(types.DistanceFeet(30)) {
		t.Errorf("move points: expected %d, got %d", types.ToTiles(types.DistanceFeet(30)), ctx.MovePoints)
	}
	if ctx.ActionPoints != 1 {
		t.Errorf("action points: expected 1, got %d", ctx.ActionPoints)
	}
	if ctx.BonusActionPoints != 1 {
		t.Errorf("bonus action points: expected 1, got %d", ctx.BonusActionPoints)
	}
	if !ctx.CanAct || !ctx.CanReact || !ctx.CanMove {
		t.Error("expected CanAct, CanReact, CanMove to be true")
	}
}

func TestNewRestCtx(t *testing.T) {
	a := &testutil.Actor{ActorID: 5}
	ctx := hooks.NewRestCtx(a, true)
	if ctx.Actor.ID() != 5 {
		t.Errorf("actor ID: expected 5, got %d", ctx.Actor.ID())
	}
	if !ctx.LongRest {
		t.Error("long rest: expected true")
	}
}

func TestNewKillCtx(t *testing.T) {
	killer := &testutil.Actor{ActorID: 1}
	victim := &testutil.Actor{ActorID: 2}
	ctx := hooks.NewKillCtx(killer, victim)
	if ctx.Killer.ID() != 1 {
		t.Errorf("killer ID: expected 1, got %d", ctx.Killer.ID())
	}
	if ctx.Victim.ID() != 2 {
		t.Errorf("victim ID: expected 2, got %d", ctx.Victim.ID())
	}
}

func TestFromCommand(t *testing.T) {
	a := &testutil.Actor{ActorID: 7}
	ctx := hooks.FromCommand(a, nil)
	if ctx == nil {
		t.Fatal("expected non-nil ActionCtx")
	}
	if ctx.Actor.ID() != 7 {
		t.Errorf("actor ID: expected 7, got %d", ctx.Actor.ID())
	}
}
