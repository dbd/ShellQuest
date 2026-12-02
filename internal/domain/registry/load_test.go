package registry_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	"github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/feature/species"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

const shipped = "../../../content"

func features(t *testing.T) *feature.Registry {
	t.Helper()
	r := feature.NewRegistry()
	for _, register := range []func(*feature.Registry) error{
		species.RegisterAll, class.RegisterAll, feature.RegisterAll, effects.RegisterAll,
	} {
		if err := register(r); err != nil {
			t.Fatalf("register features: %v", err)
		}
	}
	return r
}

// TestLoadDir_Shipped loads the shipped content and expects every key below to
// be registered. Content may hold more than these lists; each extra key is
// logged as not covered, which `make content_check` shows.
func TestLoadDir_Shipped(t *testing.T) {
	r, err := registry.LoadDir(shipped, features(t))
	if err != nil {
		t.Fatalf("LoadDir:\n%v", err)
	}

	classes := []types.ClassKey{
		types.ClassBarbarian, types.ClassFighter, types.ClassWizard,
	}
	for _, key := range classes {
		if _, ok := r.Classes.Get(key); !ok {
			t.Errorf("class %q not loaded", key)
		}
	}
	for _, spec := range r.Classes.All() {
		if !slices.Contains(classes, spec.Key) {
			t.Logf("not covered: class %q", spec.Key)
		}
	}

	species := []types.SpeciesKey{
		types.SpeciesElfHigh, types.SpeciesHuman,
	}
	for _, key := range species {
		if _, ok := r.Species.Get(key); !ok {
			t.Errorf("species %q not loaded", key)
		}
	}
	for _, spec := range r.Species.All() {
		if !slices.Contains(species, spec.Key) {
			t.Logf("not covered: species %q", spec.Key)
		}
	}

	backgrounds := []types.BackgroundKey{
		types.BackgroundAcolyte, types.BackgroundCriminal, types.BackgroundSage, types.BackgroundSoldier,
	}
	for _, key := range backgrounds {
		if _, ok := r.Backgrounds.Get(key); !ok {
			t.Errorf("background %q not loaded", key)
		}
	}
	for _, spec := range r.Backgrounds.All() {
		if !slices.Contains(backgrounds, spec.Key) {
			t.Logf("not covered: background %q", spec.Key)
		}
	}

	spells := []types.SpellKey{
		types.SpellFireBolt,
		types.SpellBurningHands, types.SpellMagicMissile, types.SpellShield, types.SpellThunderwave,
	}
	for _, key := range spells {
		if _, ok := r.Spells.Get(key); !ok {
			t.Errorf("spell %q not loaded", key)
		}
	}
	for _, spec := range r.Spells.All() {
		if !slices.Contains(spells, spec.Key) {
			t.Logf("not covered: spell %q", spec.Key)
		}
	}

	itemKeys := []types.ItemKey{
		types.ItemKeyArmorBreastplate, types.ItemKeyArmorChainMail, types.ItemKeyArmorChainShirt,
		types.ItemKeyArmorHalfPlateArmor, types.ItemKeyArmorHide, types.ItemKeyArmorLeather,
		types.ItemKeyArmorPadded, types.ItemKeyArmorPlate, types.ItemKeyArmorRingMail,
		types.ItemKeyArmorScaleMail, types.ItemKeyArmorSplint, types.ItemKeyArmorStuddedLeather,

		types.ItemKeyWeaponBattleaxe, types.ItemKeyWeaponBlowgun, types.ItemKeyWeaponClub,
		types.ItemKeyWeaponDagger, types.ItemKeyWeaponDart, types.ItemKeyWeaponFlail,
		types.ItemKeyWeaponGlaive, types.ItemKeyWeaponGreataxe, types.ItemKeyWeaponGreatclub,
		types.ItemKeyWeaponGreatsword, types.ItemKeyWeaponHalberd, types.ItemKeyWeaponHandaxe,
		types.ItemKeyWeaponHandCrossbow, types.ItemKeyWeaponHeavyCrossbow, types.ItemKeyWeaponJavelin,
		types.ItemKeyWeaponLance, types.ItemKeyWeaponLightCrossbow, types.ItemKeyWeaponLightHammer,
		types.ItemKeyWeaponLongsword, types.ItemKeyWeaponMace, types.ItemKeyWeaponMaul,
		types.ItemKeyWeaponMorningstar, types.ItemKeyWeaponPike, types.ItemKeyWeaponQuarterstaff,
		types.ItemKeyWeaponRapier, types.ItemKeyWeaponScimitar, types.ItemKeyWeaponShortbow,
		types.ItemKeyWeaponShortsword, types.ItemKeyWeaponSickle, types.ItemKeyWeaponSling,
		types.ItemKeyWeaponSpear, types.ItemKeyWeaponTrident, types.ItemKeyWeaponUnarmedStrike,
		types.ItemKeyWeaponWarhammer, types.ItemKeyWeaponWarPick, types.ItemKeyWeaponWhip,
	}
	for _, key := range itemKeys {
		item, err := r.Items.NewWithParams(key, nil, items.Ctx{})
		if err != nil {
			t.Errorf("item %q not loaded: %v", key, err)
			continue
		}
		if item.Key() != key {
			t.Errorf("item %q built with key %q", key, item.Key())
		}
	}
	for _, key := range r.Items.Keys() {
		if !slices.Contains(itemKeys, key) {
			t.Logf("not covered: item %q", key)
		}
	}
}

func TestLoadDir_Rejects(t *testing.T) {
	const shield = "spells/level-1/shield.json"
	const wizard = "classes/wizard.json"

	data := []struct {
		name   string
		change func(t *testing.T, dir string)
		want   string
	}{
		{"invalid JSON", replace("backgrounds.json", "[", "[!"), "invalid character"},
		{"unknown field", replace(shield, `"Level": 1,`, `"Level": 1, "Extra": 1,`), "unknown field"},
		{"data after value", appendTo(wizard, "{}"), "unexpected data"},
		{"unknown enum", replace(shield, `"Cost": "reaction"`, `"Cost": "nope"`), `unknown action cost "nope"`},
		{"unknown die", replace("spells/cantrip/fire_bolt.json", `"DamageDice": ["d10"]`, `"DamageDice": ["d7"]`), `unknown die "d7"`},
		{"unknown tag", replace(shield, `"Tags": []`, `"Tags": ["tag.nope"]`), `unknown tag "tag.nope"`},
		{"undeclared spell key", replace(shield, `"spell.shield"`, `"spell.nope"`), `field Key: unknown spell key "spell.nope"`},
		{"unknown effect", replace(shield, `"Effect": "Shielded"`, `"Effect": "Nope"`), `field Effect: unknown effect type "Nope"`},
		{"unknown feature", replace("species/human.json", "feature.human.resourceful", "feature.nope"), `unknown feature "feature.nope"`},
		{"unknown item category", replace("items/armor.json", "tag.armor.category.medium", "tag.armor.category.nope"), "tag.armor.category.nope"},
		{"armor filed as a weapon", replace("items/armor.json", "tag.item.category.armor", "tag.item.category.weapon"), `field Armor: must be set only when Category is "tag.item.category.armor"`},
		{"weapon without a weapon spec", replace("items/armor.json", "tag.item.category.armor", "tag.item.category.weapon"), `field Weapon: must be set only when Category is "tag.item.category.weapon"`},
		{"eligible spell not loaded", replace(wizard, `"spell.shield"`, `"spell.wish"`), `spell "spell.wish" is not in the spell catalog`},
		{"eligible spell at wrong level", replace(wizard, `"0": ["spell.fire_bolt"]`, `"0": ["spell.shield"]`), `spell "spell.shield" is level 1, listed under 0`},
		{"spell in wrong directory", replace(shield, `"Level": 1`, `"Level": 2`), "does not match directory level-1"},
		{"duplicate key", copyFile("species/human.json", "species/other.json"), `duplicate key "species.human"`},
		{"unknown spell directory", func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "spells", "level-10"), 0o755); err != nil {
				t.Fatal(err)
			}
		}, "expected a cantrip or level-1 to level-9 directory"},
		{"missing catalog", func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, "backgrounds.json")); err != nil {
				t.Fatal(err)
			}
		}, "backgrounds.json"},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS(shipped)); err != nil {
				t.Fatal(err)
			}
			d.change(t, dir)

			r, err := registry.LoadDir(dir, features(t))
			if err == nil || !strings.Contains(err.Error(), d.want) {
				t.Errorf("expected error containing %q, got %v", d.want, err)
			}
			if r != nil {
				t.Error("expected no registry on failure")
			}
		})
	}
}

// TestLoadDir_ReportsEveryError breaks three catalogs, one of them with a file
// that cannot be decoded, and expects all three in the one error.
func TestLoadDir_ReportsEveryError(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(shipped)); err != nil {
		t.Fatal(err)
	}
	replace("backgrounds.json", "[", "[!")(t, dir)
	replace("species/human.json", "feature.human.resourceful", "feature.nope")(t, dir)
	replace("spells/level-1/shield.json", `"Effect": "Shielded"`, `"Effect": "Nope"`)(t, dir)

	_, err := registry.LoadDir(dir, features(t))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"invalid character", `unknown feature "feature.nope"`, `unknown effect type "Nope"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected error containing %q, got:\n%v", want, err)
		}
	}
}

type change func(t *testing.T, dir string)

func replace(file, old, new string) change {
	return func(t *testing.T, dir string) {
		t.Helper()
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), old) {
			t.Fatalf("%s does not contain %s", file, old)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func appendTo(file, text string) change {
	return func(t *testing.T, dir string) {
		t.Helper()
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(data, text...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func copyFile(from, to string) change {
	return func(t *testing.T, dir string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, from))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, to), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
