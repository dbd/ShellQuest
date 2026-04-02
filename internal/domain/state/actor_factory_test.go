package state

import (
	"testing"

	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	featurespecies "github.com/dbd/ShellQuest/internal/domain/feature/species"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/items/weapon"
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
	itemReg := items.NewRegistry()
	if err := weapon.RegisterWeapons(itemReg); err != nil {
		t.Fatalf("RegisterWeapons: %v", err)
	}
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

func TestNewActor_WithEquipment(t *testing.T) {
	f := &Factory{}
	itemID := types.NewItemInstanceID()
	actor, err := f.NewActor(map[string]any{
		"hp":    10,
		"maxHp": 10,
		"equipment": types.ActorEquipmentSpec{
			Weapon: itemID,
		},
	})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	eq := actor.Equipment()
	if eq.Weapon == nil || *eq.Weapon != itemID {
		t.Errorf("expected weapon slot = %d, got %v", itemID, eq.Weapon)
	}
}
