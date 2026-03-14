package types

type Tag interface {
	String() string
}

// Tags is a simple set of string labels for categorizing attacks and effects
type Tags map[Tag]struct{}

// Has checks if a tag exists
func (t Tags) Has(tag Tag) bool {
	_, ok := t[tag]
	return ok
}

// Add adds a tag to the set
func (t Tags) Add(tag Tag) {
	t[tag] = struct{}{}
}

// Remove removes a tag from the set
func (t Tags) Remove(tag Tag) {
	delete(t, tag)
}

// DamageType represents different damage categories
type DamageType string

const (
	DamageSlashing    DamageType = "slashing"
	DamagePiercing    DamageType = "piercing"
	DamageBludgeoning DamageType = "bludgeoning"
	DamageFire        DamageType = "fire"
	DamageCold        DamageType = "cold"
	DamageLightning   DamageType = "lightning"
	DamagePoison      DamageType = "poison"
	DamageAcid        DamageType = "acid"
	DamageNecrotic    DamageType = "necrotic"
	DamageRadiant     DamageType = "radiant"
	DamageForce       DamageType = "force"
	DamagePsychic     DamageType = "psychic"
)

func (t DamageType) String() string {
	return string(t)
}

type WeaponSkill string

const (
	WeaponFinesse   WeaponSkill = "finesse"
	WeaponLight     WeaponSkill = "light"
	WeaponThrown    WeaponSkill = "thrown"
	WeaponHeavy     WeaponSkill = "heavy"
	WeaponTwoHanded WeaponSkill = "two_handed"
	WeaponVersatile WeaponSkill = "versatile"
)

func (t WeaponSkill) String() string {
	return string(t)
}

type AttackType string

const (
	AttackMelee        AttackType = "melee"
	AttackRanged       AttackType = "ranged" // consumes ammo
	AttackThrown       AttackType = "thrown" // consumes item
	AttackMagic        AttackType = "magic"
	AttackWeapon       AttackType = "weapon"
	AttackUnarmed      AttackType = "unarmed"
	AttackAttack       AttackType = "attack"
	AttackSpell        AttackType = "spell"
	AttackDirectDamage AttackType = "direct_damage"
)

func (t AttackType) String() string {
	return string(t)
}
