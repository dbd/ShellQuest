package registry

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/specs/background"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/specs/species"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// The checks below confirm that keys and references name something that
// exists. Enums, dice and tags are already resolved by decoding. Each returns
// every problem it finds.

func checkItem(tmpl types.ItemTemplate) []error {
	var errs []error
	if _, err := types.ItemKeyFromString(string(tmpl.Key)); err != nil {
		errs = append(errs, field("Key", err))
	}
	if err := checkTag[types.ItemCategory](tmpl.Category.String()); err != nil {
		errs = append(errs, field("Category", err))
	}
	if tmpl.Weapon != nil {
		if err := checkTag[types.WeaponCategory](tmpl.Weapon.Category.String()); err != nil {
			errs = append(errs, field("Weapon.Category", err))
		}
		if err := checkTag[types.DamageType](tmpl.Weapon.DamageType.String()); err != nil {
			errs = append(errs, field("Weapon.DamageType", err))
		}
	}
	if tmpl.Armor != nil {
		if err := checkTag[types.ArmorCategory](tmpl.Armor.Category.String()); err != nil {
			errs = append(errs, field("Armor.Category", err))
		}
	}
	return append(errs, CheckItemKind(tmpl)...)
}

// CheckItemKind confirms the item category agrees with the spec the template
// carries: a weapon has a weapon spec, an armor has an armor spec, and nothing
// else has either. Saved item templates are checked with it too.
func CheckItemKind(tmpl types.ItemTemplate) []error {
	var errs []error
	if (tmpl.Category == types.ItemWeapon) != (tmpl.Weapon != nil) {
		errs = append(errs, field("Weapon", fmt.Errorf("must be set only when Category is %q", types.ItemWeapon)))
	}
	if (tmpl.Category == types.ItemArmor) != (tmpl.Armor != nil) {
		errs = append(errs, field("Armor", fmt.Errorf("must be set only when Category is %q", types.ItemArmor)))
	}
	return errs
}

func checkSpecies(spec species.SpeciesSpec, features Features) []error {
	var errs []error
	if _, err := types.SpeciesKeyFromString(string(spec.Key)); err != nil {
		errs = append(errs, field("Key", err))
	}
	if _, err := types.SpeciesTypeFromString(string(spec.Type)); err != nil {
		errs = append(errs, field("Type", err))
	}
	for _, language := range spec.Languages {
		if _, err := types.LanguageFromString(string(language)); err != nil {
			errs = append(errs, field("Languages", err))
		}
	}
	for _, grant := range spec.Features {
		errs = append(errs, checkFeatures("Features", grant.GrantFeatures, features)...)
	}
	return errs
}

func checkBackground(spec background.BackgroundSpec, features Features) []error {
	var errs []error
	if _, err := types.BackgroundKeyFromString(string(spec.Key)); err != nil {
		errs = append(errs, field("Key", err))
	}
	return append(errs, checkFeatures("GrantFeatures", spec.GrantFeatures, features)...)
}

func checkClass(spec class.ClassSpec, features Features) []error {
	var errs []error
	if types.ClassKeyFromString(string(spec.Key)) == types.ClassUnknown {
		errs = append(errs, field("Key", fmt.Errorf("unknown class key %q", spec.Key)))
	}
	for _, resource := range spec.Resources {
		if _, err := types.ResourceKeyFromString(string(resource)); err != nil {
			errs = append(errs, field("Resources", err))
		}
	}
	if source := spec.SpellcastingProfile.Source; source != "" {
		if _, err := types.SpellSourceKeyFromString(string(source)); err != nil {
			errs = append(errs, field("SpellcastingProfile.Source", err))
		}
	}
	for _, grant := range spec.Progression {
		errs = append(errs, checkFeatures("Progression", grant.GrantFeatures, features)...)
	}
	for _, keys := range spec.EligibleSpells {
		for _, key := range keys {
			if _, err := types.SpellKeyFromString(string(key)); err != nil {
				errs = append(errs, field("EligibleSpells", err))
			}
		}
	}
	return errs
}

func checkSpell(spec spell.SpellSpec) []error {
	var errs []error
	if _, err := types.SpellKeyFromString(string(spec.Key)); err != nil {
		errs = append(errs, field("Key", err))
	}
	if _, err := types.SpellSchoolFromString(string(spec.School)); err != nil {
		errs = append(errs, field("School", err))
	}
	if spec.DamageType != "" {
		if err := checkTag[types.DamageType](spec.DamageType.String()); err != nil {
			errs = append(errs, field("DamageType", err))
		}
	}
	if spec.Effect != "" {
		if _, err := types.EffectTypeFromString(string(spec.Effect)); err != nil {
			errs = append(errs, field("Effect", err))
		}
	}
	if spec.ReactionTrigger != "" {
		if _, err := types.ReactionTriggerFromString(string(spec.ReactionTrigger)); err != nil {
			errs = append(errs, field("ReactionTrigger", err))
		}
	}
	if spec.SavingThrow != nil && spec.SavingThrow.Against != "" {
		if _, err := types.EffectTypeFromString(string(spec.SavingThrow.Against)); err != nil {
			errs = append(errs, field("SavingThrow.Against", err))
		}
	}
	return errs
}

// checkEligibleSpells confirms every class's eligible spells were loaded, at
// the level the class lists them under.
func checkEligibleSpells(r *Registry) []error {
	var errs []error
	for _, spec := range r.Classes.All() {
		for level, keys := range spec.EligibleSpells {
			for _, key := range keys {
				loaded, ok := r.Spells.Get(key)
				if !ok {
					errs = append(errs, fmt.Errorf("class %q EligibleSpells: spell %q is not in the spell catalog", spec.Key, key))
					continue
				}
				if loaded.Level != level {
					errs = append(errs, fmt.Errorf("class %q EligibleSpells: spell %q is level %d, listed under %d", spec.Key, key, loaded.Level, level))
				}
			}
		}
	}
	return errs
}

func checkFeatures(name string, keys []types.FeatureKey, features Features) []error {
	var errs []error
	for _, key := range keys {
		if !features.Has(key) {
			errs = append(errs, field(name, fmt.Errorf("unknown feature %q", key)))
		}
	}
	return errs
}

// checkTag confirms key names a declared tag of type T
func checkTag[T types.Tag](key string) error {
	if _, ok := types.TagFromString(key).(T); !ok {
		var kind T
		return fmt.Errorf("unknown %T %q", kind, key)
	}
	return nil
}

func field(name string, err error) error {
	return fmt.Errorf("field %s: %w", name, err)
}
