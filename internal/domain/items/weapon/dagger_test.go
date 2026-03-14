package weapon_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/items/weapon"
	"github.com/dbd/ShellQuest/internal/domain/types"
)



func TestTemplateDagger(t *testing.T) {
	tmpl := weapon.TemplateDagger()
	if tmpl == nil {
		t.Fatal("expected non-nil template")
	}
	if tmpl.Key != "weapon.dagger" {
		t.Errorf("key: expected weapon.dagger, got %q", tmpl.Key)
	}
	if tmpl.BaseName != "Dagger" {
		t.Errorf("base name: expected Dagger, got %q", tmpl.BaseName)
	}
	if tmpl.Weapon == nil {
		t.Fatal("expected non-nil WeaponSpec")
	}
	if len(tmpl.Weapon.DamageDice) == 0 {
		t.Error("expected non-empty DamageDice")
	}
	if tmpl.Weapon.DamageType != types.DamagePiercing {
		t.Errorf("damage type: expected DamagePiercing, got %v", tmpl.Weapon.DamageType)
	}
	if tmpl.Weapon.RangeNormal != 20 {
		t.Errorf("range normal: expected 20, got %d", tmpl.Weapon.RangeNormal)
	}
	if tmpl.Weapon.RangeLong != 60 {
		t.Errorf("range long: expected 60, got %d", tmpl.Weapon.RangeLong)
	}
	if !tmpl.Weapon.Tags.Has(types.AttackMelee) {
		t.Error("expected AttackMelee tag")
	}
	if !tmpl.Weapon.Tags.Has(types.WeaponFinesse) {
		t.Error("expected WeaponFinesse tag")
	}
	if !tmpl.Weapon.Tags.Has(types.WeaponLight) {
		t.Error("expected WeaponLight tag")
	}
	if !tmpl.Weapon.Tags.Has(types.AttackThrown) {
		t.Error("expected AttackThrown tag")
	}
}
