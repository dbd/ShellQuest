package weapon

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func TestTemplateUnarmedStrike(t *testing.T) {
	tmpl := TemplateUnarmedStrike()
	if tmpl == nil {
		t.Fatal("expected non-nil template")
	}
	if tmpl.Key != types.ItemKeyWeaponUnarmedStrike {
		t.Errorf("key: expected weapon.unarmed_strike, got %q", tmpl.Key)
	}
	if tmpl.BaseName != "Unarmed Strike" {
		t.Errorf("base name: expected Unarmed Strike, got %q", tmpl.BaseName)
	}
	if tmpl.Weapon == nil {
		t.Fatal("expected non-nil WeaponSpec")
	}
	if tmpl.Weapon.BaseDamage != 1 {
		t.Errorf("base damage: expected 1, got %d", tmpl.Weapon.BaseDamage)
	}
	if tmpl.Weapon.DamageType != types.DamageBludgeoning {
		t.Errorf("damage type: expected DamageBludgeoning, got %v", tmpl.Weapon.DamageType)
	}
	if !tmpl.Weapon.Tags.Has(types.AttackMelee) {
		t.Error("expected AttackMelee tag")
	}
	if !tmpl.Weapon.Tags.Has(types.ItemWeapon) {
		t.Error("expected ItemWeapon tag")
	}
}
