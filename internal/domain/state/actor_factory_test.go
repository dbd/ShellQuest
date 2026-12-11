package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	featurespecies "github.com/dbd/ShellQuest/internal/domain/feature/species"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestNewActor_AutoID(t *testing.T) {
	f := &Factory{}
	actor, err := f.NewActor(map[string]any{"hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if actor.ID() == 0 {
		t.Error("expected non-zero auto-generated ID")
	}
}

func TestNewActor_ExplicitID(t *testing.T) {
	f := &Factory{}
	actor, err := f.NewActor(map[string]any{"id": uint64(5), "hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if actor.ID() != types.ActorID(5) {
		t.Errorf("expected ID=5, got %d", actor.ID())
	}
}

func TestNewActor_WithEffects(t *testing.T) {
	f := &Factory{}
	actor, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"effects": []types.Effect{
			{Type: types.EffectCharmed},
		},
	})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	if !actor.HasAnyEffect([]types.EffectType{types.EffectCharmed}) {
		t.Error("expected EffectCharmed applied")
	}
}

func TestNewActor_WithFeatures_NoRegistry_ReturnsError(t *testing.T) {
	f := &Factory{} // no FeatureRegistry
	_, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"features": []feature.FeatureSpec{
			{Type: types.FeatureLucky},
		},
	})
	if err == nil {
		t.Error("expected error when features requested but no FeatureRegistry")
	}
}

func TestNewActor_WithFeatures_WithRegistry(t *testing.T) {
	reg := feature.NewRegistry()
	if err := featurespecies.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f := &Factory{FeatureRegistry: reg}
	actor, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"features": []feature.FeatureSpec{
			{Type: types.FeatureLucky},
		},
	})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	found := false
	for _, feat := range actor.Features() {
		if feat.Type() == types.FeatureLucky {
			found = true
		}
	}
	if !found {
		t.Error("expected Lucky feature on actor")
	}
}

// dashes is actor's Dash features.
func dashes(actor *Actor) []feature.Feature {
	var ds []feature.Feature
	for _, feat := range actor.Features() {
		if feat.Type() == types.FeatureDash {
			ds = append(ds, feat)
		}
	}
	return ds
}

// TestNewActor_Dash: a new actor has exactly one Dash; a loaded actor keeps
// its saved Dash and gets no second one.
func TestNewActor_Dash(t *testing.T) {
	f := &Factory{}
	actor, err := f.NewActor(map[string]any{"hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	if got := dashes(actor); len(got) != 1 {
		t.Errorf("new actor: want one Dash, got %d", len(got))
	}

	reg := feature.NewRegistry()
	if err := feature.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f = &Factory{FeatureRegistry: reg}
	saved := types.FeatureInstanceID(4242)
	loaded, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"features": []feature.FeatureSpec{
			{Type: types.FeatureDash, Params: map[string]any{"id": uint64(saved)}},
		},
	})
	if err != nil {
		t.Fatalf("NewActor (loaded): %v", err)
	}
	if got := dashes(loaded); len(got) != 1 || got[0].ID() != saved {
		t.Errorf("loaded actor: want only the saved Dash %d, got %v", saved, got)
	}
}

func TestNewActor_WithInventory_NoRegistry_ReturnsError(t *testing.T) {
	f := &Factory{} // no ItemRegistry
	_, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"inventory": []types.ItemSpec{
			{Key: types.ItemKeyWeaponDagger},
		},
	})
	if err == nil {
		t.Error("expected error when inventory requested but no ItemRegistry")
	}
}

func TestNewActor_WithInventory_WithRegistry(t *testing.T) {
	itemReg := registry.GlobalRegistry.Items
	featReg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(featReg); err != nil {
		t.Fatalf("featureeffects.RegisterAll: %v", err)
	}
	f := &Factory{FeatureRegistry: featReg, ItemRegistry: itemReg}
	actor, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"inventory": []types.ItemSpec{
			{Key: types.ItemKeyWeaponDagger},
		},
	})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	if actor.Inventory().GetKey(types.ItemKeyWeaponDagger) == nil {
		t.Error("expected dagger in inventory")
	}
}

func TestNewActor_Classes_KnownSpells_RoundTrip(t *testing.T) {
	f := &Factory{}
	classes := map[types.ClassKey]types.ClassProgress{
		types.ClassWizard: {
			Class:       types.ClassWizard,
			Level:       3,
			KnownSpells: []types.SpellKey{types.SpellFireBolt, types.SpellShield},
		},
	}
	actor, err := f.NewActor(map[string]any{"hp": 10, "maxHp": 10, "classes": classes})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}

	// Flatten and reload to exercise the roundtrip.
	// The flattened params include inventory/features (unarmed strike), so the
	// reload factory needs registries.
	itemReg := registry.GlobalRegistry.Items
	featReg := feature.NewRegistry()
	if err := feature.RegisterAll(featReg); err != nil {
		t.Fatalf("feature.RegisterAll: %v", err)
	}
	if err := featureeffects.RegisterAll(featReg); err != nil {
		t.Fatalf("featureeffects.RegisterAll: %v", err)
	}
	f2 := &Factory{FeatureRegistry: featReg, ItemRegistry: itemReg}
	flat := types.FlattenParams(actor.ToParams())
	actor2, err := f2.NewActor(flat)
	if err != nil {
		t.Fatalf("NewActor reload: %v", err)
	}

	cs, ok := actor2.SpellClass(types.SpellFireBolt)
	if !ok || len(cs) == 0 || cs[0] != types.ClassWizard {
		t.Errorf("expected FireBolt known under Wizard, got %v ok=%v", cs, ok)
	}
	if actor2.ClassLevel(types.ClassWizard) != 3 {
		t.Errorf("expected Wizard level 3, got %d", actor2.ClassLevel(types.ClassWizard))
	}
}

func TestNewActor_WithEquipment(t *testing.T) {
	itemReg := registry.GlobalRegistry.Items
	f := &Factory{ItemRegistry: itemReg}
	itemID := types.NewItemInstanceID()
	actor, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"inventory": []types.ItemSpec{
			{Key: types.ItemKeyWeaponDagger, Params: map[string]any{"id": uint64(itemID)}},
		},
		"equipment": types.ActorEquipmentSpec{
			Weapon: itemID,
		},
	})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	eq := actor.Equipment()
	if eq.Weapon == nil || *eq.Weapon != itemID {
		t.Fatalf("expected weapon slot = %d, got %v", itemID, eq.Weapon)
	}
	assertEquippedWeaponFeature(t, actor)
}

func TestNewActor_EquipmentNotInInventory_LeavesSlotEmpty(t *testing.T) {
	f := &Factory{}
	actor, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"equipment": types.ActorEquipmentSpec{
			Weapon: types.NewItemInstanceID(),
		},
	})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	w := actor.EquippedWeapon()
	if w == nil || w.Key() != types.ItemKeyWeaponUnarmedStrike {
		t.Errorf("expected unarmed strike equipped, got %v", w)
	}
}

// assertEquippedWeaponFeature checks the actor has exactly one weapon feature
// and that the equipped weapon's granted-feature reference points at it.
func assertEquippedWeaponFeature(t *testing.T, a *Actor) {
	t.Helper()
	var weaponFeats []feature.Feature
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureWeapon {
			weaponFeats = append(weaponFeats, feat)
		}
	}
	if len(weaponFeats) != 1 {
		t.Fatalf("weapon features: want 1, got %d", len(weaponFeats))
	}
	eq, ok := a.EquippedWeapon().(items.Equipable)
	if !ok {
		t.Fatal("equipped weapon is not Equipable")
	}
	if g := eq.GrantedFeature(); g == nil || *g != weaponFeats[0].ID() {
		t.Errorf("granted feature: want %d, got %v", weaponFeats[0].ID(), g)
	}
}
