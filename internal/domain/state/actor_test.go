package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// hookFeature is a minimal feature that implements hooks.BeforeAttack for testing hook accessors.
type hookFeature struct {
	id types.FeatureInstanceID
}

func (f *hookFeature) ID() types.FeatureInstanceID           { return f.id }
func (f *hookFeature) Type() types.FeatureKey                { return "test.hook" }
func (f *hookFeature) Name() string                          { return "TestHook" }
func (f *hookFeature) Priority() int                         { return 0 }
func (f *hookFeature) ToParams() types.Params                { return nil }
func (f *hookFeature) BeforeAttack(_ *hooks.AttackCtx) error { return nil }

func TestActor_Accessors(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{
		"id":            uint64(42),
		"name":          "Hero",
		"hp":            25,
		"maxHp":         30,
		"baseMoveSpeed": 30,
	})

	if actor.ID() != 42 {
		t.Errorf("ID: expected 42, got %d", actor.ID())
	}
	if actor.Name() != "Hero" {
		t.Errorf("Name: expected Hero, got %q", actor.Name())
	}
	if actor.HP() != 25 {
		t.Errorf("HP: expected 25, got %d", actor.HP())
	}
	if actor.MaxHP() != 30 {
		t.Errorf("MaxHP: expected 30, got %d", actor.MaxHP())
	}
	if actor.IsDead() {
		t.Error("expected not dead")
	}
	if actor.Movement() != 30 {
		t.Errorf("Movement: expected 30, got %d", actor.Movement())
	}
	if actor.ClassLevel(types.ClassBarbarian) != 0 {
		t.Error("ClassLevel: expected 0 for unset class")
	}
	if slots := actor.SpellSlotsRemaining(); slots[1] != 0 {
		t.Error("SpellSlotsRemaining: expected 0")
	}
	if eq := actor.Equipment(); eq.Weapon == nil || eq.Armor != nil {
		t.Error("Equipment: expected weapon set to unarmed strike, armor nil")
	}
	if inv := actor.Inventory(); len(inv) != 1 {
		t.Errorf("Inventory: expected 1 item (unarmed strike), got %d", len(inv))
	}
	if actor.EquippedArmor() != nil {
		t.Error("EquippedArmor: expected nil")
	}
	if actor.EquippedWeapon() == nil {
		t.Error("EquippedWeapon: expected unarmed strike")
	}
}

func TestActor_IsDead_WhenHPZero(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 0, "maxHp": 10})
	if !actor.IsDead() {
		t.Error("expected dead when HP=0")
	}
}

func TestActor_Stats(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 10, "maxHp": 10})
	stats := actor.Stats()
	if stats.Str != 10 {
		t.Errorf("expected Str=10, got %d", stats.Str)
	}
}

func TestActor_ProficiencyBonus(t *testing.T) {
	data := []struct {
		classes map[types.ClassKey]types.ClassProgress
		out     int
	}{
		{nil, 1}, // tl=0: 0/4+1=1
		{map[types.ClassKey]types.ClassProgress{types.ClassBarbarian: {Level: 1}}, 2}, // tl=1: 0+2=2
		{map[types.ClassKey]types.ClassProgress{types.ClassBarbarian: {Level: 4}}, 2}, // tl=4: 1+1=2
		{map[types.ClassKey]types.ClassProgress{types.ClassBarbarian: {Level: 5}}, 3}, // tl=5: 1+2=3
	}
	for _, d := range data {
		f := &Factory{}
		actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 10, "maxHp": 10})
		actor.classes = d.classes
		if got := actor.ProficiencyBonus(); got != d.out {
			t.Errorf("classes=%v: expected ProficiencyBonus=%d, got %d", d.classes, d.out, got)
		}
	}
}

func TestActor_HasAnyEffect(t *testing.T) {
	actorID := types.ActorID(1)
	_, actor := newActorInState(t, actorID, 10)
	eff := types.Effect{Type: types.EffectCharmed}
	err := actor.addEffect(&eff)
	if err != nil {
		t.Error("unexpected error adding charmed effect")
	}

	if !actor.HasAnyEffect([]types.EffectType{types.EffectCharmed}) {
		t.Error("expected HasAnyEffect=true for present effect")
	}
	if actor.HasAnyEffect([]types.EffectType{types.EffectRaging}) {
		t.Error("expected HasAnyEffect=false for absent effect")
	}
}

func TestActor_Effects(t *testing.T) {
	actorID := types.ActorID(1)
	_, actor := newActorInState(t, actorID, 10)
	eff := types.Effect{Type: types.EffectCharmed}
	err := actor.addEffect(&eff)
	if err != nil {
		t.Error("unexpected error adding charmed effect")
	}

	effs := actor.Effects()
	if len(effs) != 1 {
		t.Fatalf("expected 1 effect, got %d", len(effs))
	}
	if effs[0].Type != types.EffectCharmed {
		t.Errorf("expected EffectCharmed, got %v", effs[0].Type)
	}
}

func TestActor_HookAccessors(t *testing.T) {
	actorID := types.ActorID(1)
	_, actor := newActorInState(t, actorID, 10)

	stub := &hookFeature{id: types.NewFeatureInstanceID()}
	actor.addFeature(stub)

	if len(actor.BeforeAttackHooks()) == 0 {
		t.Error("expected BeforeAttackHooks to return stub")
	}

	// Smoke-test remaining hook accessors return without panic.
	_ = actor.BeforeActionHooks()
	_ = actor.AfterActionHooks()
	_ = actor.OnHitHooks()
	_ = actor.ModifyAttackingDamageHooks()
	_ = actor.ModifyIncomingDamageHooks()
	_ = actor.BeforeDamageHooks()
	_ = actor.AfterDamageHooks()
	_ = actor.OnTurnStartHooks()
	_ = actor.OnTurnEndHooks()
	_ = actor.ModifyTurnBudgetHooks()
	_ = actor.BeforeTargetHooks()
	_ = actor.ReactionHooks()
	_ = actor.BeforeRollHooks()
	_ = actor.ModifyRollHooks()
	_ = actor.AfterRollHooks()
}

// TestActor_BadEquipment verifies that EquippedArmor/Weapon return nil when the
// equipment slot points to an item ID not present in the inventory.
func TestActor_BadEquipment(t *testing.T) {
	f := &Factory{}
	actor, _ := f.NewActor(map[string]any{"id": uint64(1), "hp": 10, "maxHp": 10})
	itemID := types.NewItemInstanceID()
	actor.equipment.Weapon = &itemID
	actor.equipment.Armor = &itemID
	if actor.EquippedArmor() != nil {
		t.Error("EquippedArmor: expected nil when item not in inventory")
	}
	if actor.EquippedWeapon() != nil {
		t.Error("EquippedWeapon: expected nil when item not in inventory")
	}
}
