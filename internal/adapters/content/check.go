package content

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/specs/background"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/specs/species"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// The checks below confirm that keys and references name something that
// exists. Enums, dice and tags are already resolved by decoding.

func checkItem(tmpl types.ItemTemplate) error {
	if _, err := types.ItemKeyFromString(string(tmpl.Key)); err != nil {
		return field("Key", err)
	}
	if err := checkTag[types.ItemCategory](tmpl.Category.String()); err != nil {
		return field("Category", err)
	}
	if tmpl.Weapon != nil {
		if err := checkTag[types.WeaponCategory](tmpl.Weapon.Category.String()); err != nil {
			return field("Weapon.Category", err)
		}
		if err := checkTag[types.DamageType](tmpl.Weapon.DamageType.String()); err != nil {
			return field("Weapon.DamageType", err)
		}
	}
	if tmpl.Armor != nil {
		if err := checkTag[types.ArmorCategory](tmpl.Armor.Category.String()); err != nil {
			return field("Armor.Category", err)
		}
	}
	return nil
}

func checkSpecies(spec species.SpeciesSpec, features *feature.Registry) error {
	if _, err := types.SpeciesKeyFromString(string(spec.Key)); err != nil {
		return field("Key", err)
	}
	if _, err := types.SpeciesTypeFromString(string(spec.Type)); err != nil {
		return field("Type", err)
	}
	for _, language := range spec.Languages {
		if _, err := types.LanguageFromString(string(language)); err != nil {
			return field("Languages", err)
		}
	}
	for _, grant := range spec.Features {
		if err := checkFeatures(grant.GrantFeatures, features); err != nil {
			return field("Features", err)
		}
	}
	return nil
}

func checkBackground(spec background.BackgroundSpec, features *feature.Registry) error {
	if _, err := types.BackgroundKeyFromString(string(spec.Key)); err != nil {
		return field("Key", err)
	}
	if err := checkFeatures(spec.GrantFeatures, features); err != nil {
		return field("GrantFeatures", err)
	}
	return nil
}

func checkClass(spec class.ClassSpec, features *feature.Registry) error {
	if types.ClassKeyFromString(string(spec.Key)) == types.ClassUnknown {
		return field("Key", fmt.Errorf("unknown class key %q", spec.Key))
	}
	for _, resource := range spec.Resources {
		if _, err := types.ResourceKeyFromString(string(resource)); err != nil {
			return field("Resources", err)
		}
	}
	if source := spec.SpellcastingProfile.Source; source != "" {
		if _, err := types.SpellSourceKeyFromString(string(source)); err != nil {
			return field("SpellcastingProfile.Source", err)
		}
	}
	for _, grant := range spec.Progression {
		if err := checkFeatures(grant.GrantFeatures, features); err != nil {
			return field("Progression", err)
		}
	}
	for _, keys := range spec.EligibleSpells {
		for _, key := range keys {
			if _, err := types.SpellKeyFromString(string(key)); err != nil {
				return field("EligibleSpells", err)
			}
		}
	}
	return nil
}

func checkSpell(spec spell.SpellSpec) error {
	if _, err := types.SpellKeyFromString(string(spec.Key)); err != nil {
		return field("Key", err)
	}
	if _, err := types.SpellSchoolFromString(string(spec.School)); err != nil {
		return field("School", err)
	}
	if spec.DamageType != "" {
		if err := checkTag[types.DamageType](spec.DamageType.String()); err != nil {
			return field("DamageType", err)
		}
	}
	if spec.Effect != "" {
		if _, err := types.EffectTypeFromString(string(spec.Effect)); err != nil {
			return field("Effect", err)
		}
	}
	if spec.ReactionTrigger != "" {
		if _, err := types.ReactionTriggerFromString(string(spec.ReactionTrigger)); err != nil {
			return field("ReactionTrigger", err)
		}
	}
	if spec.SavingThrow != nil && spec.SavingThrow.Against != "" {
		if _, err := types.EffectTypeFromString(string(spec.SavingThrow.Against)); err != nil {
			return field("SavingThrow.Against", err)
		}
	}
	return nil
}

// checkEligibleSpells confirms every class's eligible spells were loaded, at
// the level the class lists them under.
func checkEligibleSpells(r *registry.Registry) error {
	for _, spec := range r.Classes.All() {
		for level, keys := range spec.EligibleSpells {
			for _, key := range keys {
				loaded, ok := r.Spells.Get(key)
				if !ok {
					return fmt.Errorf("class %q EligibleSpells: spell %q is not in the spell catalog", spec.Key, key)
				}
				if loaded.Level != level {
					return fmt.Errorf("class %q EligibleSpells: spell %q is level %d, listed under %d", spec.Key, key, loaded.Level, level)
				}
			}
		}
	}
	return nil
}

func checkFeatures(keys []types.FeatureKey, features *feature.Registry) error {
	for _, key := range keys {
		if !features.Has(key) {
			return fmt.Errorf("unknown feature %q", key)
		}
	}
	return nil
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
