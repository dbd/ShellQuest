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

func TagFromString(s string) Tag {
	switch s {
	case "tag.damage.slashing":
		return DamageSlashing
	case "tag.damage.piercing":
		return DamagePiercing
	case "tag.damage.bludgeoning":
		return DamageBludgeoning
	case "tag.damage.fire":
		return DamageFire
	case "tag.damage.cold":
		return DamageCold
	case "tag.damage.lightning":
		return DamageLightning
	case "tag.damage.poison":
		return DamagePoison
	case "tag.damage.acid":
		return DamageAcid
	case "tag.damage.necrotic":
		return DamageNecrotic
	case "tag.damage.radiant":
		return DamageRadiant
	case "tag.damage.force":
		return DamageForce
	case "tag.damage.psychic":
		return DamagePsychic

	case "tag.weapon.finesse":
		return WeaponFinesse
	case "tag.weapon.light":
		return WeaponLight
	case "tag.weapon.thrown":
		return WeaponThrown
	case "tag.weapon.heavy":
		return WeaponHeavy
	case "tag.weapon.two_handed":
		return WeaponTwoHanded
	case "tag.weapon.versatile":
		return WeaponVersatile

	case "tag.attack.melee":
		return AttackMelee
	case "tag.attack.ranged": // consumes ammo:
		return AttackRanged
	case "tag.attack.thrown": // consumes item:
		return AttackThrown
	case "tag.attack.magic":
		return AttackMagic
	case "tag.attack.weapon":
		return AttackWeapon
	case "tag.attack.unarmed":
		return AttackUnarmed
	case "tag.attack.attack":
		return AttackAttack
	case "tag.attack.spell":
		return AttackSpell
	case "tag.attack.direct_damage":
		return AttackDirectDamage
	}
	return nil
}
