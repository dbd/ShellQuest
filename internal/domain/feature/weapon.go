package feature

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Rage implements the Rogue's Rage feature
type Weapon struct {
	id     types.FeatureInstanceID
	itemID types.ItemInstanceID
	weapon items.Weapon
}

// NewWeapon creates a new weapon feature instance
func NewWeapon(itemID types.ItemInstanceID, weapon items.Weapon) *Weapon {
	return &Weapon{
		id:     types.NewFeatureInstanceID(),
		itemID: itemID,
		weapon: weapon,
	}
}

// Type returns the feature type
func (f *Weapon) Type() types.FeatureKey {
	return types.FeatureWeapon
}

// ID returns the instance ID
func (f *Weapon) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *Weapon) Name() string {
	return f.weapon.Name()
}

// Priority returns execution priority (default)
func (f *Weapon) Priority() int {
	return 0
}

// ToParams exposes only the id; weapon features are re-derived from the
// actor's equipment rather than saved.
func (f *Weapon) ToParams() types.Params {
	return types.Params{
		"id": {
			Default: uint64(f.id),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set:     func(v any) { f.id = types.FeatureInstanceID(v.(uint64)) },
		},
	}
}

func (f *Weapon) BeforeAttack(actx *hooks.AttackCtx) error {
	actx.HitBonus += f.weapon.ToHit()
	return nil
}

func (f *Weapon) BeforeDamage(dctx *hooks.DamageCtx) error {
	if !dctx.Tags.Has(types.AttackWeapon) {
		return nil
	}
	dctx.BaseDamage += f.weapon.BaseDamage()
	dctx.BaseDamage += rules.AttackBonus(dctx.Attacker, dctx.Tags, false)
	for _, die := range f.weapon.RollDamage() {
		dctx.Dice = append(dctx.Dice, die)
		roll := die.Roll(dctx.Rng)
		dctx.Rolls = append(dctx.Rolls, roll)
		dctx.Damage += roll
	}
	return nil
}
