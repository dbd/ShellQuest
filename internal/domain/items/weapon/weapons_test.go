package weapon

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

type weaponCase struct {
	fn         func() *types.ItemTemplate
	key        types.ItemKey
	name       string
	damageType types.DamageType
	category   types.WeaponCategory
	tags       []types.Tag
}

func TestWeaponTemplates(t *testing.T) {
	cases := []weaponCase{
		// Unarmed
		{
			fn:         TemplateUnarmedStrike,
			key:        types.ItemKeyWeaponUnarmedStrike,
			name:       "Unarmed Strike",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee},
		},
		// Simple Melee
		{
			fn:         TemplateClub,
			key:        types.ItemKeyWeaponClub,
			name:       "Club",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.WeaponLight},
		},
		{
			fn:         TemplateDagger,
			key:        types.ItemKeyWeaponDagger,
			name:       "Dagger",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.WeaponFinesse, types.WeaponLight, types.AttackThrown},
		},
		{
			fn:         TemplateGreatclub,
			key:        types.ItemKeyWeaponGreatclub,
			name:       "Greatclub",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateHandaxe,
			key:        types.ItemKeyWeaponHandaxe,
			name:       "Handaxe",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.AttackThrown, types.WeaponLight},
		},
		{
			fn:         TemplateJavelin,
			key:        types.ItemKeyWeaponJavelin,
			name:       "Javelin",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.AttackThrown},
		},
		{
			fn:         TemplateLightHammer,
			key:        types.ItemKeyWeaponLightHammer,
			name:       "Light Hammer",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.AttackThrown, types.WeaponLight},
		},
		{
			fn:         TemplateMace,
			key:        types.ItemKeyWeaponMace,
			name:       "Mace",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee},
		},
		{
			fn:         TemplateQuarterstaff,
			key:        types.ItemKeyWeaponQuarterstaff,
			name:       "Quarterstaff",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.WeaponVersatile},
		},
		{
			fn:         TemplateSickle,
			key:        types.ItemKeyWeaponSickle,
			name:       "Sickle",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.WeaponLight},
		},
		{
			fn:         TemplateSpear,
			key:        types.ItemKeyWeaponSpear,
			name:       "Spear",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackMelee, types.AttackThrown, types.WeaponVersatile},
		},
		// Simple Ranged
		{
			fn:         TemplateDart,
			key:        types.ItemKeyWeaponDart,
			name:       "Dart",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackThrown, types.WeaponFinesse},
		},
		{
			fn:         TemplateLightCrossbow,
			key:        types.ItemKeyWeaponLightCrossbow,
			name:       "Light Crossbow",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackRanged, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateShortbow,
			key:        types.ItemKeyWeaponShortbow,
			name:       "Shortbow",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackRanged, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateSling,
			key:        types.ItemKeyWeaponSling,
			name:       "Sling",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategorySimple,
			tags:       []types.Tag{types.AttackRanged},
		},
		// Martial Melee
		{
			fn:         TemplateBattleaxe,
			key:        types.ItemKeyWeaponBattleaxe,
			name:       "Battleaxe",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee},
		},
		{
			fn:         TemplateFlail,
			key:        types.ItemKeyWeaponFlail,
			name:       "Flail",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee},
		},
		{
			fn:         TemplateGlaive,
			key:        types.ItemKeyWeaponGlaive,
			name:       "Glaive",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponHeavy, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateGreataxe,
			key:        types.ItemKeyWeaponGreataxe,
			name:       "Greataxe",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponHeavy, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateGreatsword,
			key:        types.ItemKeyWeaponGreatsword,
			name:       "Greatsword",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponHeavy, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateHalberd,
			key:        types.ItemKeyWeaponHalberd,
			name:       "Halberd",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponHeavy, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateLance,
			key:        types.ItemKeyWeaponLance,
			name:       "Lance",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponHeavy, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateLongsword,
			key:        types.ItemKeyWeaponLongsword,
			name:       "Longsword",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponVersatile},
		},
		{
			fn:         TemplateMaul,
			key:        types.ItemKeyWeaponMaul,
			name:       "Maul",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponHeavy, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateMorningstar,
			key:        types.ItemKeyWeaponMorningstar,
			name:       "Morningstar",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee},
		},
		{
			fn:         TemplatePike,
			key:        types.ItemKeyWeaponPike,
			name:       "Pike",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponHeavy, types.WeaponTwoHanded},
		},
		{
			fn:         TemplateRapier,
			key:        types.ItemKeyWeaponRapier,
			name:       "Rapier",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponFinesse},
		},
		{
			fn:         TemplateScimitar,
			key:        types.ItemKeyWeaponScimitar,
			name:       "Scimitar",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponFinesse, types.WeaponLight},
		},
		{
			fn:         TemplateShortsword,
			key:        types.ItemKeyWeaponShortsword,
			name:       "Shortsword",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponFinesse, types.WeaponLight},
		},
		{
			fn:         TemplateTrident,
			key:        types.ItemKeyWeaponTrident,
			name:       "Trident",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.AttackThrown, types.WeaponVersatile},
		},
		{
			fn:         TemplateWarhammer,
			key:        types.ItemKeyWeaponWarhammer,
			name:       "Warhammer",
			damageType: types.DamageBludgeoning,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponVersatile},
		},
		{
			fn:         TemplateWarPick,
			key:        types.ItemKeyWeaponWarPick,
			name:       "War Pick",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponVersatile},
		},
		{
			fn:         TemplateWhip,
			key:        types.ItemKeyWeaponWhip,
			name:       "Whip",
			damageType: types.DamageSlashing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackMelee, types.WeaponFinesse},
		},
		// Martial Ranged
		{
			fn:         TemplateBlowgun,
			key:        types.ItemKeyWeaponBlowgun,
			name:       "Blowgun",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackRanged},
		},
		{
			fn:         TemplateHandCrossbow,
			key:        types.ItemKeyWeaponHandCrossbow,
			name:       "Hand Crossbow",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackRanged, types.WeaponLight},
		},
		{
			fn:         TemplateHeavyCrossbow,
			key:        types.ItemKeyWeaponHeavyCrossbow,
			name:       "Heavy Crossbow",
			damageType: types.DamagePiercing,
			category:   types.WeaponCategoryMartial,
			tags:       []types.Tag{types.AttackRanged, types.WeaponHeavy, types.WeaponTwoHanded},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmpl := c.fn()
			if tmpl == nil {
				t.Fatal("nil template")
			}
			if tmpl.Key != c.key {
				t.Errorf("key: want %v, got %v", c.key, tmpl.Key)
			}
			if tmpl.BaseName != c.name {
				t.Errorf("name: want %q, got %q", c.name, tmpl.BaseName)
			}
			if tmpl.Weapon == nil {
				t.Fatal("nil WeaponSpec")
			}
			if tmpl.Weapon.DamageType != c.damageType {
				t.Errorf("damageType: want %v, got %v", c.damageType, tmpl.Weapon.DamageType)
			}
			if tmpl.Weapon.Category != c.category {
				t.Errorf("category: want %v, got %v", c.category, tmpl.Weapon.Category)
			}
			for _, tag := range c.tags {
				if !tmpl.Weapon.Tags.Has(tag) {
					t.Errorf("missing tag %v", tag)
				}
			}
		})
	}
}
