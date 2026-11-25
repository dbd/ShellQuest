package items

import (
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Weapon interface {
	types.Item
	Category() types.WeaponCategory
	Range() (types.DistanceFeet, types.DistanceFeet)
	ToHit() int
	BaseDamage() int
	RollDamage() dice.Dice
	Tags() types.Tags
	TargetSpec() targeting.TargetSpec
	// This will need the feature of the actor
	// but maybe this just lives in the resolver/reducer?
	// commenting out for now to avoid import cycles
	// Mastery(a Equipper) types.WeaponMastery
}

type Armor interface {
	types.Item
	Category() types.ArmorCategory
	AC() int
	Strength() int
	StealthDisadvantage() bool
	Tags() types.Tags
}

type Shield interface {
	types.Item
	AC() int
	Strength() int
	Stealth() bool
	Tags() types.Tags
}

type Tool interface {
	types.Item
	Ability() types.Stat
	DC() int
	Crafts() []types.Item
}

type Equipable interface {
	types.Item
	GrantedFeature() *types.FeatureInstanceID
	SetGrantedFeature(id types.FeatureInstanceID)
	ClearGrantedFeature()
}

// AsArmor returns i as Armor if it is one. A nil item is not armor.
func AsArmor(i types.Item) (Armor, bool) {
	a, ok := i.(Armor)
	return a, ok
}

// AsWeapon returns i as a Weapon if it is one. A nil item is not a weapon.
func AsWeapon(i types.Item) (Weapon, bool) {
	w, ok := i.(Weapon)
	return w, ok
}
