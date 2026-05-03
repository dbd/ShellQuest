package feature

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

// --- Armor tests ---

func TestFeatureArmor_Accessors(t *testing.T) {
	armor := &testutil.StubArmorItem{ItemName: "Chain Mail", ItemAC: 16}
	f := NewArmor(types.ItemInstanceID(1), armor)

	if f.Type() != types.FeatureArmor {
		t.Errorf("type: expected FeatureArmor, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: expected non-zero")
	}
	if f.Name() != "Chain Mail" {
		t.Errorf("name: expected Chain Mail, got %q", f.Name())
	}
	if f.Priority() != 0 {
		t.Errorf("priority: expected 0, got %d", f.Priority())
	}
}

// --- Weapon tests ---

func TestFeatureWeapon_Accessors(t *testing.T) {
	weapon := &testutil.StubWeaponItem{ItemName: "Sword", ItemDamage: 4, ItemToHit: 2}
	f := NewWeapon(types.ItemInstanceID(2), weapon)

	if f.Type() != types.FeatureWeapon {
		t.Errorf("type: expected FeatureWeapon, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: expected non-zero")
	}
	if f.Name() != "Sword" {
		t.Errorf("name: expected Sword, got %q", f.Name())
	}
	if f.Priority() != 0 {
		t.Errorf("priority: expected 0, got %d", f.Priority())
	}
}

func TestFeatureWeapon_BeforeAttack(t *testing.T) {
	weapon := &testutil.StubWeaponItem{ItemName: "Sword", ItemToHit: 3}
	f := NewWeapon(types.ItemInstanceID(2), weapon)

	ctx := &hooks.AttackCtx{HitBonus: 0}
	if err := f.BeforeAttack(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.HitBonus != 3 {
		t.Errorf("hit bonus: expected 3, got %d", ctx.HitBonus)
	}
}

func TestFeatureWeapon_BeforeDamage_NoDice(t *testing.T) {
	weapon := &testutil.StubWeaponItem{ItemName: "Dagger", ItemDamage: 2}
	f := NewWeapon(types.ItemInstanceID(2), weapon)

	// STR 10 → modifier 0, so ability bonus adds 0 to BaseDamage
	attacker := testutil.NewMockActor(1).WithStats(types.Stats{Str: 10})
	ctx := &hooks.DamageCtx{BaseDamage: 0, Damage: 0, Rng: testutil.FixedRNG{}, Attacker: attacker}
	ctx.Tags = types.Tags{types.AttackWeapon: struct{}{}}
	if err := f.BeforeDamage(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ctx.BaseDamage != 2 {
		t.Errorf("base damage: expected 2, got %d", ctx.BaseDamage)
	}
}

func TestFeatureWeapon_BeforeDamage_WithDice(t *testing.T) {
	weapon := &testutil.StubWeaponItem{
		ItemName: "Greatsword",
		ItemDice: dice.Dice{dice.D6, dice.D6},
	}
	f := NewWeapon(types.ItemInstanceID(3), weapon)

	attacker := testutil.NewMockActor(1).WithStats(types.Stats{Str: 10})
	ctx := &hooks.DamageCtx{BaseDamage: 0, Damage: 0, Rng: testutil.FixedRNG{}, Attacker: attacker}
	ctx.Tags = types.Tags{types.AttackWeapon: struct{}{}}
	if err := f.BeforeDamage(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// FixedRNG.Roll always returns 1, so 2d6 → damage += 2
	if ctx.Damage != 2 {
		t.Errorf("damage: expected 2 from 2d6 (Roll=1 each), got %d", ctx.Damage)
	}
}
