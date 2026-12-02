package registry

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/dbd/ShellQuest/internal/domain/specs/background"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/specs/species"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Features reports which feature keys content may grant. *feature.Registry
// satisfies it; the feature package imports this one, so it is not named here.
type Features interface {
	Has(key types.FeatureKey) bool
}

// LoadDir reads the item, species, background, class and spell catalogs under
// dir into a new registry set. The JSON keys are the spec field names. It
// checks that keys and references exist; it does not judge values, install the
// set, or build any item or feature. Every problem found is reported, joined
// into one error, and no set is returned.
func LoadDir(dir string, features Features) (*Registry, error) {
	r := NewEmpty()

	errs := loadItems(filepath.Join(dir, "items"), r)
	errs = append(errs, loadSpecies(filepath.Join(dir, "species"), features, r)...)
	errs = append(errs, loadBackgrounds(filepath.Join(dir, "backgrounds.json"), features, r)...)
	errs = append(errs, loadClasses(filepath.Join(dir, "classes"), features, r)...)
	errs = append(errs, loadSpells(filepath.Join(dir, "spells"), r)...)
	errs = append(errs, checkEligibleSpells(r)...)

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return r, nil
}

func loadItems(dir string, r *Registry) []error {
	paths, err := jsonFiles(dir)
	if err != nil {
		return []error{err}
	}
	var errs []error
	seen := map[types.ItemKey]string{}
	for _, path := range paths {
		var tmpls []types.ItemTemplate
		if err := decodeFile(path, &tmpls); err != nil {
			errs = append(errs, err)
			continue
		}
		for _, tmpl := range tmpls {
			errs = append(errs, add(seen, path, tmpl.Key, checkItem(tmpl), func() error { return r.Items.RegisterTemplate(tmpl) })...)
		}
	}
	return errs
}

func loadSpecies(dir string, features Features, r *Registry) []error {
	paths, err := jsonFiles(dir)
	if err != nil {
		return []error{err}
	}
	var errs []error
	seen := map[types.SpeciesKey]string{}
	for _, path := range paths {
		var specs []species.SpeciesSpec
		if err := decodeFile(path, &specs); err != nil {
			errs = append(errs, err)
			continue
		}
		for _, spec := range specs {
			errs = append(errs, add(seen, path, spec.Key, checkSpecies(spec, features), func() error { return r.Species.Register(spec) })...)
		}
	}
	return errs
}

func loadBackgrounds(path string, features Features, r *Registry) []error {
	var specs []background.BackgroundSpec
	if err := decodeFile(path, &specs); err != nil {
		return []error{err}
	}
	var errs []error
	seen := map[types.BackgroundKey]string{}
	for _, spec := range specs {
		errs = append(errs, add(seen, path, spec.Key, checkBackground(spec, features), func() error { return r.Backgrounds.Register(spec) })...)
	}
	return errs
}

func loadClasses(dir string, features Features, r *Registry) []error {
	paths, err := jsonFiles(dir)
	if err != nil {
		return []error{err}
	}
	var errs []error
	seen := map[types.ClassKey]string{}
	for _, path := range paths {
		var spec class.ClassSpec
		if err := decodeFile(path, &spec); err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, add(seen, path, spec.Key, checkClass(spec, features), func() error { return r.Classes.Register(spec) })...)
	}
	return errs
}

// loadSpells reads one spell per file from the cantrip and level-N directories
// under dir. A spell's Level must match the directory it is filed in.
func loadSpells(dir string, r *Registry) []error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []error{err}
	}
	var errs []error
	seen := map[types.SpellKey]string{}
	for _, entry := range entries {
		levelDir := filepath.Join(dir, entry.Name())
		level, ok := spellDirLevel(entry.Name())
		if !ok || !entry.IsDir() {
			errs = append(errs, fmt.Errorf("%s: expected a cantrip or level-1 to level-9 directory", levelDir))
			continue
		}
		paths, err := jsonFiles(levelDir)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, path := range paths {
			var spec spell.SpellSpec
			if err := decodeFile(path, &spec); err != nil {
				errs = append(errs, err)
				continue
			}
			checkErrs := checkSpell(spec)
			if spec.Level != level {
				checkErrs = append(checkErrs, field("Level", fmt.Errorf("%d does not match directory %s", spec.Level, entry.Name())))
			}
			errs = append(errs, add(seen, path, spec.Key, checkErrs, func() error { return r.Spells.Register(spec) })...)
		}
	}
	return errs
}

func spellDirLevel(name string) (int, bool) {
	if name == "cantrip" {
		return 0, true
	}
	for level := 1; level <= 9; level++ {
		if name == "level-"+strconv.Itoa(level) {
			return level, true
		}
	}
	return 0, false
}

// add registers one catalog entry unless its checks failed, naming its file and
// key in every error. seen maps each key to the file that first defined it.
func add[K ~string](seen map[K]string, path string, key K, checkErrs []error, register func() error) []error {
	if first, ok := seen[key]; ok {
		return []error{fmt.Errorf("%s: duplicate key %q, first defined in %s", path, key, first)}
	}
	seen[key] = path
	if len(checkErrs) == 0 {
		if err := register(); err != nil {
			checkErrs = []error{err}
		}
	}
	errs := make([]error, 0, len(checkErrs))
	for _, err := range checkErrs {
		errs = append(errs, fmt.Errorf("%s %q: %w", path, key, err))
	}
	return errs
}

// jsonFiles returns the .json files directly inside dir, in name order
func jsonFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	return paths, nil
}

// decodeFile decodes the single JSON value in the file at path into dst,
// rejecting fields the spec does not have.
func decodeFile(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := dec.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: unexpected data after the JSON value", path)
	}
	return nil
}
