package dummies_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/items/weapon"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	_ "github.com/dbd/ShellQuest/internal/testutil/fixtures"
)

func newFactory(t *testing.T) *state.Factory {
	t.Helper()
	fac, err := state.NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	return fac
}

func TestBuild_ClassGrantsAndResourceUsed(t *testing.T) {
	fac := newFactory(t)
	a, err := dummies.Actor().
		Class(types.ClassBarbarian, 3).
		ResourceUsed(types.ClassBarbarian, types.ResourceRage, 1).
		Build(fac)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	var rage *class.Rage
	for _, f := range a.Features() {
		if r, ok := f.(*class.Rage); ok {
			rage = r
		}
	}
	if rage == nil {
		t.Fatal("Barbarian 3 has no Rage")
	}
	if rage.ClassKey() != types.ClassBarbarian {
		t.Errorf("Rage.ClassKey: want %v, got %v", types.ClassBarbarian, rage.ClassKey())
	}

	pool := a.GetResource(types.ResourceRage)
	if pool == nil {
		t.Fatal("no Rage pool")
	}
	if pool.Used != 1 {
		t.Errorf("Rage Used: want 1, got %d", pool.Used)
	}
	if want := rules.ResourceCapacity(types.ResourceRage, 3); pool.Uses != want {
		t.Errorf("Rage Uses: want %d, got %d", want, pool.Uses)
	}
}

func TestBuild_StubFeatureIsDispatched(t *testing.T) {
	fac := newFactory(t)
	stub := &testutil.StubOnHit{StubFeature: testutil.StubFeature{FeatureID: 99, FeatureKey: "test.dummies.onhit"}}
	a, err := dummies.Actor().Feature(stub).Build(fac)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	onHit := hooks.Of[hooks.OnHit](a.Hooks())
	if len(onHit) != 1 || onHit[0] != hooks.OnHit(stub) {
		t.Fatalf("want the stub as the only OnHit hook, got %v", onHit)
	}
	if !a.HasFeature(stub.ID()) {
		t.Errorf("stub ID %d not found on actor", stub.ID())
	}
}

func TestBuild_DuplicateStubKeyFails(t *testing.T) {
	fac := newFactory(t)
	key := types.FeatureKey("test.dummies.dup")
	if _, err := dummies.Actor().Feature(&testutil.StubOnHit{StubFeature: testutil.StubFeature{FeatureKey: key}}).Build(fac); err != nil {
		t.Fatalf("first Build: %v", err)
	}
	if _, err := dummies.Actor().Feature(&testutil.StubOnHit{StubFeature: testutil.StubFeature{FeatureKey: key}}).Build(fac); err == nil {
		t.Error("expected an error registering the same stub key twice")
	}
}

func TestBuild_BuildsShareNoResourcePools(t *testing.T) {
	fac := newFactory(t)
	b := dummies.Actor().Class(types.ClassFighter, 1).ResourceUsed(types.ClassFighter, types.ResourceSecondWind, 0)
	a1, err := b.Build(fac)
	if err != nil {
		t.Fatalf("Build a1: %v", err)
	}
	a2, err := b.Build(fac)
	if err != nil {
		t.Fatalf("Build a2: %v", err)
	}
	if a1.GetResource(types.ResourceSecondWind) == a2.GetResource(types.ResourceSecondWind) {
		t.Error("two builds share one Second Wind pool")
	}
}

func TestBuild_InventoryKeepsItemID(t *testing.T) {
	fac := newFactory(t)
	dagger, err := items.NewWeapon(*weapon.TemplateDagger())
	if err != nil {
		t.Fatalf("NewWeapon: %v", err)
	}
	a, err := dummies.Actor().Inventory(dagger).Build(fac)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if a.Inventory().GetItem(dagger.ID()) == nil {
		t.Errorf("dagger %d not in inventory", dagger.ID())
	}
}

func TestBuild_ScalarParams(t *testing.T) {
	fac := newFactory(t)
	stats := types.Stats{Str: 16, Dex: 14, Con: 12, Int: 10, Wis: 8, Cha: 6}
	budget := types.TurnBudget{}
	a, err := dummies.Actor().
		ID(42).
		Name("Pat").
		HP(17).
		MoveSpeed(25).
		Stats(stats).
		Class(types.ClassWizard, 1).
		KnownSpells(types.ClassWizard, types.SpellFireBolt).
		PreparedSpells(types.ClassWizard, types.SpellFireBolt).
		SpellSlots([10]int{0, 2}).
		Budget(budget).
		Build(fac)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if a.ID() != 42 || a.Name() != "Pat" || a.HP() != 17 || a.MaxHP() != 17 {
		t.Errorf("id/name/hp: got %d %q %d/%d", a.ID(), a.Name(), a.HP(), a.MaxHP())
	}
	if a.Movement() != 25 {
		t.Errorf("Movement: want 25, got %d", a.Movement())
	}
	if a.Stats() != stats {
		t.Errorf("Stats: want %+v, got %+v", stats, a.Stats())
	}
	if a.SpellSlotsRemaining()[1] != 2 {
		t.Errorf("level 1 slots: want 2, got %d", a.SpellSlotsRemaining()[1])
	}
	if _, ok := a.SpellClass(types.SpellFireBolt); !ok {
		t.Error("Fire Bolt not prepared for Wizard")
	}
}

func TestPresetsBuild(t *testing.T) {
	presets := map[string]func(*state.Factory) (*state.Actor, error){
		"wizard":    dummies.NewWizard,
		"barbarian": dummies.NewBarbarian,
		"fighter":   dummies.NewFighter,
		"goblin":    dummies.NewGoblin,
	}
	for name, build := range presets {
		t.Run(name, func(t *testing.T) {
			if _, err := build(newFactory(t)); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		})
	}
}
