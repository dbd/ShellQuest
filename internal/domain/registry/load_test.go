package registry_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	"github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/feature/species"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/items/armor"
	"github.com/dbd/ShellQuest/internal/domain/items/weapon"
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

// TestLoadDir_MatchesCompiled checks the shipped catalogs against the Go
// definitions they were ported from. The differences applied to the compiled
// side below are the intended ones.
func TestLoadDir_MatchesCompiled(t *testing.T) {
	got, err := registry.LoadDir(shipped, features(t))
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	want := registry.New()

	wantSpells, gotSpells := want.Spells.All(), got.Spells.All()
	if len(gotSpells) != len(wantSpells) {
		t.Fatalf("spells: expected %d, got %d", len(wantSpells), len(gotSpells))
	}
	for i, spec := range wantSpells {
		expectSame(t, string(spec.Key), spec, gotSpells[i])
	}

	wantSpecies, gotSpecies := want.Species.All(), got.Species.All()
	if len(gotSpecies) != len(wantSpecies) {
		t.Fatalf("species: expected %d, got %d", len(wantSpecies), len(gotSpecies))
	}
	for i, spec := range wantSpecies {
		expectSame(t, string(spec.Key), spec, gotSpecies[i])
	}

	wantBackgrounds, gotBackgrounds := want.Backgrounds.All(), got.Backgrounds.All()
	if len(gotBackgrounds) != len(wantBackgrounds) {
		t.Fatalf("backgrounds: expected %d, got %d", len(wantBackgrounds), len(gotBackgrounds))
	}
	for i, spec := range wantBackgrounds {
		expectSame(t, string(spec.Key), spec, gotBackgrounds[i])
	}

	wantClasses, gotClasses := want.Classes.All(), got.Classes.All()
	if len(gotClasses) != len(wantClasses) {
		t.Fatalf("classes: expected %d, got %d", len(wantClasses), len(gotClasses))
	}
	for i, spec := range wantClasses {
		// The shipped lists hold only spells that exist in the spell catalog
		for level, keys := range spec.EligibleSpells {
			spec.EligibleSpells[level] = slices.DeleteFunc(slices.Clone(keys), func(k types.SpellKey) bool {
				_, ok := want.Spells.Get(k)
				return !ok
			})
		}
		expectSame(t, string(spec.Key), spec, gotClasses[i])
	}
}

// TestLoadDir_ItemsMatchCompiled builds every shipped item from both the loaded
// and the compiled registries and compares their templates.
func TestLoadDir_ItemsMatchCompiled(t *testing.T) {
	got, err := registry.LoadDir(shipped, features(t))
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	want := items.NewRegistry()
	if err := weapon.RegisterWeapons(want); err != nil {
		t.Fatal(err)
	}
	if err := armor.RegisterArmors(want); err != nil {
		t.Fatal(err)
	}

	var shippedItems []types.ItemTemplate
	for _, name := range []string{"armor.json", "weapon.json"} {
		var tmpls []types.ItemTemplate
		data, err := os.ReadFile(filepath.Join(shipped, "items", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &tmpls); err != nil {
			t.Fatal(err)
		}
		shippedItems = append(shippedItems, tmpls...)
	}
	if len(shippedItems) != 48 {
		t.Fatalf("expected 48 shipped items, got %d", len(shippedItems))
	}

	for _, tmpl := range shippedItems {
		wantTmpl := template(t, want, tmpl.Key)
		gotTmpl := template(t, got.Items, tmpl.Key)

		// Compiled templates leave the item category unset
		wantTmpl.Category = gotTmpl.Category
		// SRD 5.2.1 corrections made while porting
		switch tmpl.Key {
		case types.ItemKeyWeaponDagger:
			wantTmpl.Weight = 1
			wantTmpl.Weapon.Tags.Add(types.WeaponMasteryNick)
		case types.ItemKeyWeaponBattleaxe:
			wantTmpl.Weight = 4
			wantTmpl.Weapon.Tags.Remove(types.AttackThrown)
			wantTmpl.Weapon.Tags.Add(types.WeaponVersatile)
		}
		expectSame(t, string(tmpl.Key), wantTmpl, gotTmpl)
	}
}

func template(t *testing.T, r *items.Registry, key types.ItemKey) types.ItemTemplate {
	t.Helper()
	item, err := r.NewWithParams(key, nil, items.Ctx{})
	if err != nil {
		t.Fatalf("build %s: %v", key, err)
	}
	return item.ToParams()["spec"].Get().(types.ItemTemplate)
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

func expectSame(t *testing.T, name string, want, got any) {
	t.Helper()
	if !same(reflect.ValueOf(want), reflect.ValueOf(got)) {
		t.Errorf("%s differs\nwant: %+v\ngot:  %+v", name, want, got)
	}
}

// same is reflect.DeepEqual, except that an empty slice or map equals a nil
// one: JSON writes [] and {} where the Go definitions leave fields unset.
func same(a, b reflect.Value) bool {
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		return same(a.Elem(), b.Elem())
	case reflect.Struct:
		for i := range a.NumField() {
			if !same(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Slice:
		if a.Len() != b.Len() {
			return false
		}
		for i := range a.Len() {
			if !same(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Map:
		if a.Len() != b.Len() {
			return false
		}
		for _, key := range a.MapKeys() {
			other := b.MapIndex(key)
			if !other.IsValid() || !same(a.MapIndex(key), other) {
				return false
			}
		}
		return true
	default:
		return a.Equal(b)
	}
}
