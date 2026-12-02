package types

import (
	"encoding/json"
	"fmt"
	"slices"
)

type Tag interface {
	String() string
}

// Tags is a simple set of string labels for categorizing attacks and effects
type Tags map[Tag]bool

// Has checks if a tag exists
func (t Tags) Has(tag Tag) bool {
	_, ok := t[tag]
	return ok
}

// Add adds a tag to the set
func (t Tags) Add(tag Tag) {
	t[tag] = true
}

// Remove removes a tag from the set
func (t Tags) Remove(tag Tag) {
	delete(t, tag)
}

// DamageType represents different damage categories
type DamageType string

const (
	DamageSlashing    DamageType = "tag.damage.slashing"
	DamagePiercing    DamageType = "tag.damage.piercing"
	DamageBludgeoning DamageType = "tag.damage.bludgeoning"
	DamageFire        DamageType = "tag.damage.fire"
	DamageCold        DamageType = "tag.damage.cold"
	DamageLightning   DamageType = "tag.damage.lightning"
	DamagePoison      DamageType = "tag.damage.poison"
	DamageAcid        DamageType = "tag.damage.acid"
	DamageNecrotic    DamageType = "tag.damage.necrotic"
	DamageRadiant     DamageType = "tag.damage.radiant"
	DamageForce       DamageType = "tag.damage.force"
	DamageThunder     DamageType = "tag.damage.thunder"
	DamagePsychic     DamageType = "tag.damage.psychic"
)

func (t DamageType) String() string {
	return string(t)
}

type WeaponSkill string

const (
	WeaponFinesse   WeaponSkill = "tag.weapon.finesse"
	WeaponLight     WeaponSkill = "tag.weapon.light"
	WeaponThrown    WeaponSkill = "tag.weapon.thrown"
	WeaponHeavy     WeaponSkill = "tag.weapon.heavy"
	WeaponTwoHanded WeaponSkill = "tag.weapon.two_handed"
	WeaponVersatile WeaponSkill = "tag.weapon.versatile"
)

func (t WeaponSkill) String() string {
	return string(t)
}

type AttackType string

const (
	AttackMelee        AttackType = "tag.attack.melee"
	AttackRanged       AttackType = "tag.attack.ranged" // consumes ammo
	AttackThrown       AttackType = "tag.attack.thrown" // consumes item
	AttackMagic        AttackType = "tag.attack.magic"
	AttackWeapon       AttackType = "tag.attack.weapon"
	AttackUnarmed      AttackType = "tag.attack.unarmed"
	AttackAttack       AttackType = "tag.attack.attack"
	AttackSpell        AttackType = "tag.attack.spell"
	AttackDirectDamage AttackType = "tag.attack.direct_damage"
)

func (t AttackType) String() string {
	return string(t)
}

// ToStrings returns the tag keys, sorted so output is stable
func (t Tags) ToStrings() []string {
	keys := make([]string, 0, len(t))
	for tag := range t {
		keys = append(keys, tag.String())
	}
	slices.Sort(keys)
	return keys
}

func TagsFromStrings(keys []string) (Tags, error) {
	tags := make(Tags, len(keys))
	for _, key := range keys {
		tag := TagFromString(key)
		if tag == nil {
			return nil, fmt.Errorf("unknown tag %q", key)
		}
		tags.Add(tag)
	}
	return tags, nil
}

// MarshalJSON writes the tags as a sorted array of keys
func (t Tags) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.ToStrings())
}

func (t *Tags) UnmarshalJSON(data []byte) error {
	var keys []string
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	tags, err := TagsFromStrings(keys)
	if err != nil {
		return err
	}
	*t = tags
	return nil
}

// TagFromString returns the tag whose String() is s, or nil if there is none.
func TagFromString(s string) Tag {
	return tagsByKey[s]
}

var tagsByKey = func() map[string]Tag {
	all := []Tag{
		DamageSlashing, DamagePiercing, DamageBludgeoning, DamageFire, DamageCold,
		DamageLightning, DamagePoison, DamageAcid, DamageNecrotic, DamageRadiant,
		DamageForce, DamageThunder, DamagePsychic,

		WeaponFinesse, WeaponLight, WeaponThrown, WeaponHeavy, WeaponTwoHanded, WeaponVersatile,

		AttackMelee, AttackRanged, AttackThrown, AttackMagic, AttackWeapon,
		AttackUnarmed, AttackAttack, AttackSpell, AttackDirectDamage,

		ItemWeapon, ItemArmor, ItemScroll, ItemTool, ItemContainer,
		ItemPotion, ItemAmmo, ItemConsumable, ItemItem,

		WeaponCategorySimple, WeaponCategoryMartial,

		WeaponMasteryCleave, WeaponMasteryGraze, WeaponMasteryNick, WeaponMasteryPush,
		WeaponMasterySap, WeaponMasterySlow, WeaponMasteryTopple, WeaponMasteryVex,

		ArmorCategoryLight, ArmorCategoryMedium, ArmorCategoryHeavy,

		SkillAthletics,
		SkillAcrobatics, SkillSleightOfHand, SkillStealth,
		SkillArcana, SkillHistory, SkillInvestigation, SkillNature, SkillReligion,
		SkillAnimalHandling, SkillInsight, SkillMedicine, SkillPerception, SkillSurvival,
		SkillDeception, SkillIntimidation, SkillPerformance, SkillPersuasion,

		SavingThrowStrength, SavingThrowDexterity, SavingThrowConstitution,
		SavingThrowIntelligence, SavingThrowWisdom, SavingThrowCharisma,

		ToolAlchemistSupplies, ToolBrewerSupplies, ToolCalligrapherSupplies, ToolCarpenterTools,
		ToolCartographerTools, ToolCobblerTools, ToolCookUtensils, ToolGlassblowerTools,
		ToolJewelerTools, ToolLeatherworkerTools, ToolMasonTools, ToolPainterSupplies,
		ToolPotterTools, ToolSmithTools, ToolTinkerTools, ToolWeaverTools, ToolWoodcarverTools,
		ToolDisguiseKit, ToolForgeryKit, ToolHerbalismKit, ToolNavigatorTools, ToolPoisonerKit,
		ToolThievesTools,
		ToolDiceSet, ToolDragonchessSet, ToolPlayingCardSet, ToolThreeDragonAnteSet,
		ToolBagpipes, ToolDrum, ToolDulcimer, ToolFlute, ToolHorn,
		ToolLute, ToolLyre, ToolPanFlute, ToolShawm, ToolViol,
	}
	m := make(map[string]Tag, len(all))
	for _, t := range all {
		m[t.String()] = t
	}
	return m
}()
