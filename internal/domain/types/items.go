package types

import "github.com/dbd/ShellQuest/internal/domain/dice"

type Rarity int

type Item interface {
	Name() string
	ID() ItemInstanceID
	Key() ItemKey
	Rarity() Rarity
	Type() ItemCategory
	Weight() int
	ToParams() Params
}

type ItemSpec struct {
	Key    ItemKey
	Params map[string]any
}
type Inventory []*Item

func (inv Inventory) GetItem(key ItemInstanceID) Item {
	var i Item
	for _, ip := range inv {
		i = *ip
		if i.ID() == key {
			return i
		}
	}
	return nil
}

func (inv Inventory) GetKey(key ItemKey) Item {
	var i Item
	for _, ip := range inv {
		i = *ip
		if i.Key() == key {
			return i
		}
	}
	return nil
}

type ActorEquipment struct {
	Weapon *ItemInstanceID
	Armor  *ItemInstanceID
	Shield *ItemInstanceID
}

type ActorEquipmentSpec struct {
	Weapon ItemInstanceID
	Armor  ItemInstanceID
	Shield ItemInstanceID
}

const (
	RarityCommon Rarity = iota
	RarityUncommon
	RarityRare
	RarityVeryRare
	RarityLegendary
	RarityArtifact
)

type ItemCategory string

const (
	ItemWeapon     ItemCategory = "tag.item.category.weapon"
	ItemArmor      ItemCategory = "tag.item.category.armor"
	ItemScroll     ItemCategory = "tag.item.category.scroll"
	ItemTool       ItemCategory = "tag.item.category.tool"
	ItemContainer  ItemCategory = "tag.item.category.container" // Bag of holding/chest
	ItemPotion     ItemCategory = "tag.item.category.potion"
	ItemAmmo       ItemCategory = "tag.item.category.ammo"
	ItemConsumable ItemCategory = "tag.item.category.consumable"
	ItemItem       ItemCategory = "tag.item.category.item" // Rope
)

func (t ItemCategory) String() string {
	switch t {
	case ItemWeapon:
		return "Weapon"
	case ItemArmor:
		return "Armor"
	case ItemScroll:
		return "Scroll"
	case ItemTool:
		return "Tool"
	case ItemContainer:
		return "Container"
	case ItemPotion:
		return "Potion"
	case ItemAmmo:
		return "Ammo"
	case ItemConsumable:
		return "Consumable"
	case ItemItem:
		return "Item"
	default:
		return "Unknown"
	}
}

type ItemTemplate struct {
	Key      ItemKey
	Category ItemCategory
	BaseName string
	Weight   int
	Rarity   Rarity
	Weapon   *WeaponSpec
	Armor    *ArmorSpec
}

type WeaponSpec struct {
	DamageDice  dice.Dice
	DamageType  DamageType
	ToHit       int
	BaseDamage  int
	RangeNormal DistanceFeet
	RangeLong   DistanceFeet
	Category    WeaponCategory
	Tags        Tags
}

type ArmorSpec struct {
	AC                  int
	ACBonus             int
	Strength            int
	StealthDisadvantage bool
	Category            ArmorCategory
	Tags                Tags
}

type WeaponCategory string

const (
	WeaponCategorySimple  WeaponCategory = "tag.weapon.category.simple"
	WeaponCategoryMartial WeaponCategory = "tag.weapon.category.martial"
)

func (t WeaponCategory) String() string {
	switch t {
	case WeaponCategorySimple:
		return "Simple"
	case WeaponCategoryMartial:
		return "Martial"
	default:
		return "Unknown"
	}
}

type WeaponMastery string

const (
	WeaponMasteryCleave WeaponMastery = "tag.weapon.mastery.cleave"
	WeaponMasteryGraze  WeaponMastery = "tag.weapon.mastery.graze"
	WeaponMasteryNick   WeaponMastery = "tag.weapon.mastery.nick"
	WeaponMasteryPush   WeaponMastery = "tag.weapon.mastery.push"
	WeaponMasterySap    WeaponMastery = "tag.weapon.mastery.sap"
	WeaponMasterySlow   WeaponMastery = "tag.weapon.mastery.slow"
	WeaponMasteryTopple WeaponMastery = "tag.weapon.mastery.topple"
	WeaponMasteryVex    WeaponMastery = "tag.weapon.mastery.vex"
)

func (t WeaponMastery) String() string {
	switch t {
	case WeaponMasteryCleave:
		return "Cleave"
	case WeaponMasteryGraze:
		return "Graze"
	case WeaponMasteryNick:
		return "Nick"
	case WeaponMasteryPush:
		return "Push"
	case WeaponMasterySap:
		return "Sap"
	case WeaponMasterySlow:
		return "Slow"
	case WeaponMasteryTopple:
		return "Topple"
	case WeaponMasteryVex:
		return "Vex"
	default:
		return "Unknown"
	}
}

type ArmorCategory string

const (
	ArmorCategoryLight  ArmorCategory = "tag.armor.category.light"
	ArmorCategoryMedium ArmorCategory = "tag.armor.category.medium"
	ArmorCategoryHeavy  ArmorCategory = "tag.armor.category.heavy"
)

func (t ArmorCategory) String() string {
	switch t {
	case ArmorCategoryHeavy:
		return "Heavy"
	case ArmorCategoryMedium:
		return "Medium"
	case ArmorCategoryLight:
		return "Light"
	default:
		return "Unknown"
	}
}
