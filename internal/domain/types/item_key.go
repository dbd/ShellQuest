package types

import "fmt"

// ItemKey identifies a base item template
type ItemKey string

const (
	// GENERIC
	// invalid instead of unknown because I might add unknown items
	// that have to be Identified
	ItemKeyInvalid ItemKey = "item.invalid"

	// WEAPONS
	ItemKeyWeaponUnarmedStrike ItemKey = "item.weapon.unarmed_strike"
	ItemKeyWeaponClub          ItemKey = "item.weapon.club"
	ItemKeyWeaponDagger        ItemKey = "item.weapon.dagger"
	ItemKeyWeaponGreatclub     ItemKey = "item.weapon.greatclub"
	ItemKeyWeaponHandaxe       ItemKey = "item.weapon.handaxe"
	ItemKeyWeaponJavelin       ItemKey = "item.weapon.javelin"
	ItemKeyWeaponLightHammer   ItemKey = "item.weapon.lighthammer"
	ItemKeyWeaponMace          ItemKey = "item.weapon.mace"
	ItemKeyWeaponQuarterstaff  ItemKey = "item.weapon.quarterstaff"
	ItemKeyWeaponSickle        ItemKey = "item.weapon.sickle"
	ItemKeyWeaponSpear         ItemKey = "item.weapon.spear"
	ItemKeyWeaponDart          ItemKey = "item.weapon.dart"
	ItemKeyWeaponLightCrossbow ItemKey = "item.weapon.lightcrossbow"
	ItemKeyWeaponShortbow      ItemKey = "item.weapon.shortbow"
	ItemKeyWeaponSling         ItemKey = "item.weapon.sling"
	ItemKeyWeaponBattleaxe     ItemKey = "item.weapon.battleaxe"
	ItemKeyWeaponFlail         ItemKey = "item.weapon.flail"
	ItemKeyWeaponGlaive        ItemKey = "item.weapon.glaive"
	ItemKeyWeaponGreataxe      ItemKey = "item.weapon.greataxe"
	ItemKeyWeaponGreatsword    ItemKey = "item.weapon.greatsword"
	ItemKeyWeaponHalberd       ItemKey = "item.weapon.halberd"
	ItemKeyWeaponLance         ItemKey = "item.weapon.lance"
	ItemKeyWeaponLongsword     ItemKey = "item.weapon.longsword"
	ItemKeyWeaponMaul          ItemKey = "item.weapon.maul"
	ItemKeyWeaponMorningstar   ItemKey = "item.weapon.morningstar"
	ItemKeyWeaponPike          ItemKey = "item.weapon.pike"
	ItemKeyWeaponRapier        ItemKey = "item.weapon.rapier"
	ItemKeyWeaponScimitar      ItemKey = "item.weapon.scimitar"
	ItemKeyWeaponShortsword    ItemKey = "item.weapon.shortsword"
	ItemKeyWeaponTrident       ItemKey = "item.weapon.trident"
	ItemKeyWeaponWarhammer     ItemKey = "item.weapon.warhammer"
	ItemKeyWeaponWarPick       ItemKey = "item.weapon.warpick"
	ItemKeyWeaponWhip          ItemKey = "item.weapon.whip"
	ItemKeyWeaponBlowgun       ItemKey = "item.weapon.blowgun"
	ItemKeyWeaponHandCrossbow  ItemKey = "item.weapon.handcrossbow"
	ItemKeyWeaponHeavyCrossbow ItemKey = "item.weapon.heavycrossbow"

	ItemKeyArmorPadded         ItemKey = "item.armor.padded"
	ItemKeyArmorLeather        ItemKey = "item.armor.leather"
	ItemKeyArmorStuddedLeather ItemKey = "item.armor.studded_leather"
	ItemKeyArmorHide           ItemKey = "item.armor.hide"
	ItemKeyArmorChainShirt     ItemKey = "item.armor.chain_shirt"
	ItemKeyArmorScaleMail      ItemKey = "item.armor.scale_mail"
	ItemKeyArmorBreastplate    ItemKey = "item.armor.breastplate"
	ItemKeyArmorHalfPlateArmor ItemKey = "item.armor.half_plate_armor"
	ItemKeyArmorRingMail       ItemKey = "item.armor.ring_mail"
	ItemKeyArmorChainMail      ItemKey = "item.armor.chain_mail"
	ItemKeyArmorSplint         ItemKey = "item.armor.splint"
	ItemKeyArmorPlate          ItemKey = "item.armor.plate"
)

// ItemKeyFromString returns the declared item key named s
func ItemKeyFromString(s string) (ItemKey, error) {
	switch value := ItemKey(s); value {
	case ItemKeyWeaponUnarmedStrike,
		ItemKeyWeaponClub,
		ItemKeyWeaponDagger,
		ItemKeyWeaponGreatclub,
		ItemKeyWeaponHandaxe,
		ItemKeyWeaponJavelin,
		ItemKeyWeaponLightHammer,
		ItemKeyWeaponMace,
		ItemKeyWeaponQuarterstaff,
		ItemKeyWeaponSickle,
		ItemKeyWeaponSpear,
		ItemKeyWeaponDart,
		ItemKeyWeaponLightCrossbow,
		ItemKeyWeaponShortbow,
		ItemKeyWeaponSling,
		ItemKeyWeaponBattleaxe,
		ItemKeyWeaponFlail,
		ItemKeyWeaponGlaive,
		ItemKeyWeaponGreataxe,
		ItemKeyWeaponGreatsword,
		ItemKeyWeaponHalberd,
		ItemKeyWeaponLance,
		ItemKeyWeaponLongsword,
		ItemKeyWeaponMaul,
		ItemKeyWeaponMorningstar,
		ItemKeyWeaponPike,
		ItemKeyWeaponRapier,
		ItemKeyWeaponScimitar,
		ItemKeyWeaponShortsword,
		ItemKeyWeaponTrident,
		ItemKeyWeaponWarhammer,
		ItemKeyWeaponWarPick,
		ItemKeyWeaponWhip,
		ItemKeyWeaponBlowgun,
		ItemKeyWeaponHandCrossbow,
		ItemKeyWeaponHeavyCrossbow,
		ItemKeyArmorPadded,
		ItemKeyArmorLeather,
		ItemKeyArmorStuddedLeather,
		ItemKeyArmorHide,
		ItemKeyArmorChainShirt,
		ItemKeyArmorScaleMail,
		ItemKeyArmorBreastplate,
		ItemKeyArmorHalfPlateArmor,
		ItemKeyArmorRingMail,
		ItemKeyArmorChainMail,
		ItemKeyArmorSplint,
		ItemKeyArmorPlate:
		return value, nil
	default:
		return "", fmt.Errorf("unknown item key %q", s)
	}
}
