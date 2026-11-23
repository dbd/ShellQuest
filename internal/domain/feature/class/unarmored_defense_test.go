package class

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func newUnarmoredDefense(ck types.ClassKey) *UnarmoredDefense {
	return NewUnarmoredDefense(feature.Ctx{ClassKey: ck}).(*UnarmoredDefense)
}

func TestUnarmoredDefense_Accessors(t *testing.T) {
	f := newUnarmoredDefense(types.ClassBarbarian)
	if f.Type() != types.FeatureUnarmoredDefense {
		t.Errorf("Type: want FeatureUnarmoredDefense, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: want non-zero")
	}
	if f.Name() != "UnarmoredDefense" {
		t.Errorf("Name: want %q, got %q", "UnarmoredDefense", f.Name())
	}
	if f.Priority() != 0 {
		t.Errorf("Priority: want 0, got %d", f.Priority())
	}
	if f.ClassKey() != types.ClassBarbarian {
		t.Errorf("ClassKey: want ClassBarbarian, got %v", f.ClassKey())
	}
}

func TestUnarmoredDefense_ModifyAC(t *testing.T) {
	data := []struct {
		name      string
		classKey  types.ClassKey
		stats     types.Stats
		hasArmor  bool
		hasShield bool
		wantAC    int
	}{
		// Barbarian: 10 + DEX mod + CON mod when unarmored
		{"barbarian unarmored", types.ClassBarbarian, types.Stats{Dex: 14, Con: 16}, false, false, 15}, // 10+2+3
		{"barbarian with armor", types.ClassBarbarian, types.Stats{Dex: 14, Con: 16}, true, false, 0},  // no effect
		// Monk: 10 + DEX mod + WIS mod when unarmored and no shield
		{"monk unarmored", types.ClassMonk, types.Stats{Dex: 16, Wis: 14}, false, false, 15}, // 10+3+2
		{"monk with shield", types.ClassMonk, types.Stats{Dex: 16, Wis: 14}, false, true, 0}, // no effect
		{"monk with armor", types.ClassMonk, types.Stats{Dex: 16, Wis: 14}, true, false, 0},  // no effect
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			f := newUnarmoredDefense(d.classKey)
			actx := &hooks.ArmorClassCtx{
				HasArmor:  d.hasArmor,
				HasShield: d.hasShield,
				Stats:     d.stats,
			}
			if err := f.ModifyAC(actx); err != nil {
				t.Fatalf("ModifyAC: unexpected error: %v", err)
			}
			if actx.AC != d.wantAC {
				t.Errorf("AC: want %d, got %d", d.wantAC, actx.AC)
			}
		})
	}
}
