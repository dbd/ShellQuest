// Package content loads the item, species, background, class and spell catalogs
// from a directory of JSON files.
package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/specs/background"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/specs/species"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// LoadDir reads every catalog under dir into a new registry set. The JSON keys
// are the spec field names. It checks that keys and references exist; it does
// not judge values, install the set, or build any item or feature.
func LoadDir(dir string, features *feature.Registry) (*registry.Registry, error) {
	r := registry.NewEmpty()

	if err := loadItems(filepath.Join(dir, "items"), r); err != nil {
		return nil, err
	}
	if err := loadSpecies(filepath.Join(dir, "species"), features, r); err != nil {
		return nil, err
	}
	if err := loadBackgrounds(filepath.Join(dir, "backgrounds.json"), features, r); err != nil {
		return nil, err
	}
	if err := loadClasses(filepath.Join(dir, "classes"), features, r); err != nil {
		return nil, err
	}
	if err := loadSpells(filepath.Join(dir, "spells"), r); err != nil {
		return nil, err
	}
	if err := checkEligibleSpells(r); err != nil {
		return nil, err
	}

	return r, nil
}

func loadItems(dir string, r *registry.Registry) error {
	paths, err := jsonFiles(dir)
	if err != nil {
		return err
	}
	seen := map[types.ItemKey]string{}
	for _, path := range paths {
		var tmpls []types.ItemTemplate
		if err := decodeFile(path, &tmpls); err != nil {
			return err
		}
		for _, tmpl := range tmpls {
			if err := add(seen, path, tmpl.Key, checkItem(tmpl), func() error { return r.Items.RegisterTemplate(tmpl) }); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadSpecies(dir string, features *feature.Registry, r *registry.Registry) error {
	paths, err := jsonFiles(dir)
	if err != nil {
		return err
	}
	seen := map[types.SpeciesKey]string{}
	for _, path := range paths {
		var specs []species.SpeciesSpec
		if err := decodeFile(path, &specs); err != nil {
			return err
		}
		for _, spec := range specs {
			if err := add(seen, path, spec.Key, checkSpecies(spec, features), func() error { return r.Species.Register(spec) }); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadBackgrounds(path string, features *feature.Registry, r *registry.Registry) error {
	var specs []background.BackgroundSpec
	if err := decodeFile(path, &specs); err != nil {
		return err
	}
	seen := map[types.BackgroundKey]string{}
	for _, spec := range specs {
		if err := add(seen, path, spec.Key, checkBackground(spec, features), func() error { return r.Backgrounds.Register(spec) }); err != nil {
			return err
		}
	}
	return nil
}

func loadClasses(dir string, features *feature.Registry, r *registry.Registry) error {
	paths, err := jsonFiles(dir)
	if err != nil {
		return err
	}
	seen := map[types.ClassKey]string{}
	for _, path := range paths {
		var spec class.ClassSpec
		if err := decodeFile(path, &spec); err != nil {
			return err
		}
		if err := add(seen, path, spec.Key, checkClass(spec, features), func() error { return r.Classes.Register(spec) }); err != nil {
			return err
		}
	}
	return nil
}

// loadSpells reads one spell per file from the cantrip and level-N directories
// under dir. A spell's Level must match the directory it is filed in.
func loadSpells(dir string, r *registry.Registry) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	seen := map[types.SpellKey]string{}
	for _, entry := range entries {
		levelDir := filepath.Join(dir, entry.Name())
		level, ok := spellDirLevel(entry.Name())
		if !ok || !entry.IsDir() {
			return fmt.Errorf("%s: expected a cantrip or level-1 to level-9 directory", levelDir)
		}
		paths, err := jsonFiles(levelDir)
		if err != nil {
			return err
		}
		for _, path := range paths {
			var spec spell.SpellSpec
			if err := decodeFile(path, &spec); err != nil {
				return err
			}
			if spec.Level != level {
				return fmt.Errorf("%s %q: Level %d does not match directory %s", path, spec.Key, spec.Level, entry.Name())
			}
			if err := add(seen, path, spec.Key, checkSpell(spec), func() error { return r.Spells.Register(spec) }); err != nil {
				return err
			}
		}
	}
	return nil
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

// add registers one catalog entry, naming its file and key in any error. seen
// maps each key to the file that first defined it.
func add[K ~string](seen map[K]string, path string, key K, checkErr error, register func() error) error {
	if first, ok := seen[key]; ok {
		return fmt.Errorf("%s: duplicate key %q, first defined in %s", path, key, first)
	}
	seen[key] = path
	if checkErr != nil {
		return fmt.Errorf("%s %q: %w", path, key, checkErr)
	}
	if err := register(); err != nil {
		return fmt.Errorf("%s %q: %w", path, key, err)
	}
	return nil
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
