package weapon

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type spec struct {
	key          types.ItemKey
	name         string
	templateFunc func() *types.ItemTemplate
}

// RegisterAll registers all class feature factories
func RegisterWeapons(r *items.Registry) error {
	specs := []spec{
		{key: types.ItemKeyWeaponUnarmedStrike, name: "Unarmed Strike", templateFunc: TemplateUnarmedStrike},
		// Simple Melee
		{key: types.ItemKeyWeaponClub, name: "Club", templateFunc: TemplateClub},
		{key: types.ItemKeyWeaponDagger, name: "Dagger", templateFunc: TemplateDagger},
		{key: types.ItemKeyWeaponGreatclub, name: "Greatclub", templateFunc: TemplateGreatclub},
		{key: types.ItemKeyWeaponHandaxe, name: "Handaxe", templateFunc: TemplateHandaxe},
		{key: types.ItemKeyWeaponJavelin, name: "Javelin", templateFunc: TemplateJavelin},
		{key: types.ItemKeyWeaponLightHammer, name: "Light Hammer", templateFunc: TemplateLightHammer},
		{key: types.ItemKeyWeaponMace, name: "Mace", templateFunc: TemplateMace},
		{key: types.ItemKeyWeaponQuarterstaff, name: "Quarterstaff", templateFunc: TemplateQuarterstaff},
		{key: types.ItemKeyWeaponSickle, name: "Sickle", templateFunc: TemplateSickle},
		{key: types.ItemKeyWeaponSpear, name: "Spear", templateFunc: TemplateSpear},
		// Simple Ranged
		{key: types.ItemKeyWeaponDart, name: "Dart", templateFunc: TemplateDart},
		{key: types.ItemKeyWeaponLightCrossbow, name: "Light Crossbow", templateFunc: TemplateLightCrossbow},
		{key: types.ItemKeyWeaponShortbow, name: "Shortbow", templateFunc: TemplateShortbow},
		{key: types.ItemKeyWeaponSling, name: "Sling", templateFunc: TemplateSling},
		// Martial Melee
		{key: types.ItemKeyWeaponBattleaxe, name: "Battleaxe", templateFunc: TemplateBattleaxe},
		{key: types.ItemKeyWeaponFlail, name: "Flail", templateFunc: TemplateFlail},
		{key: types.ItemKeyWeaponGlaive, name: "Glaive", templateFunc: TemplateGlaive},
		{key: types.ItemKeyWeaponGreataxe, name: "Greataxe", templateFunc: TemplateGreataxe},
		{key: types.ItemKeyWeaponGreatsword, name: "Greatsword", templateFunc: TemplateGreatsword},
		{key: types.ItemKeyWeaponHalberd, name: "Halberd", templateFunc: TemplateHalberd},
		{key: types.ItemKeyWeaponLance, name: "Lance", templateFunc: TemplateLance},
		{key: types.ItemKeyWeaponLongsword, name: "Longsword", templateFunc: TemplateLongsword},
		{key: types.ItemKeyWeaponMaul, name: "Maul", templateFunc: TemplateMaul},
		{key: types.ItemKeyWeaponMorningstar, name: "Morningstar", templateFunc: TemplateMorningstar},
		{key: types.ItemKeyWeaponPike, name: "Pike", templateFunc: TemplatePike},
		{key: types.ItemKeyWeaponRapier, name: "Rapier", templateFunc: TemplateRapier},
		{key: types.ItemKeyWeaponScimitar, name: "Scimitar", templateFunc: TemplateScimitar},
		{key: types.ItemKeyWeaponShortsword, name: "Shortsword", templateFunc: TemplateShortsword},
		{key: types.ItemKeyWeaponTrident, name: "Trident", templateFunc: TemplateTrident},
		{key: types.ItemKeyWeaponWarhammer, name: "Warhammer", templateFunc: TemplateWarhammer},
		{key: types.ItemKeyWeaponWarPick, name: "War Pick", templateFunc: TemplateWarPick},
		{key: types.ItemKeyWeaponWhip, name: "Whip", templateFunc: TemplateWhip},
		// Martial Ranged
		{key: types.ItemKeyWeaponBlowgun, name: "Blowgun", templateFunc: TemplateBlowgun},
		{key: types.ItemKeyWeaponHandCrossbow, name: "Hand Crossbow", templateFunc: TemplateHandCrossbow},
		{key: types.ItemKeyWeaponHeavyCrossbow, name: "Heavy Crossbow", templateFunc: TemplateHeavyCrossbow},
	}
	for _, spec := range specs {
		if err := r.RegisterFactory(spec.key, func(params map[string]any, ctx items.Ctx) (types.Item, error) {
			t := spec.templateFunc()
			i, err := items.NewWeapon(*t)
			if err != nil {
				return nil, err
			}
			bp := i.ToParams()
			types.ApplyParams(bp, params)
			return i, nil
		}); err != nil {
			return fmt.Errorf("failed to register %s factory: %w", spec.name, err)
		}
	}

	return nil
}
