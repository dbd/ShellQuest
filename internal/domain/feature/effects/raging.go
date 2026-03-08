package effects

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Raging implements the Rogue's Raging feature
type Raging struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey

	// state
	targeted bool
	attacked bool
}

// NewRaging creates a new Raging feature instance
func NewRaging(id types.FeatureInstanceID, ck types.ClassKey) *Raging {
	return &Raging{
		id:       id,
		classKey: ck,
		targeted: false,
		attacked: false,
	}
}

// Type returns the feature type
func (f *Raging) Type() types.FeatureKey {
	return types.FeatureRaging
}

// ID returns the instance ID
func (f *Raging) ID() types.FeatureInstanceID {
	return f.id
}

// Name returns the feature name
func (f *Raging) Name() string {
	return "Raging"
}

// Priority returns execution priority (default)
func (f *Raging) Priority() int {
	return 0
}

// ClassKey returns the class key
func (f *Raging) ClassKey() types.ClassKey {
	return f.classKey
}

// ClassKey returns the class key
func (f *Raging) Dispel() hooks.DispelResult {
	if !f.targeted && !f.attacked {
		return hooks.DispelResult{
			InstanceID: f.id,
			Reason:     "did not attack or be attacked",
		}
	}
	return hooks.DispelResult{}
}

// ClassKey returns the class key
func (f *Raging) ModifyIncomingDamage(ctx *hooks.DamageCtx) error {
	if slices.Contains([]types.DamageType{types.DamageBludgeoning, types.DamagePiercing, types.DamageSlashing}, ctx.DamageType) {
		ctx.Damage = ctx.Damage / 2
	}
	return nil
}

// ClassKey returns the class key
func (f *Raging) ModifyAttackDamage(ctx *hooks.DamageCtx) error {
	cl := ctx.Attacker.ClassLevel(f.classKey)
	damage := (cl / 8) + 2
	if cl == 8 {
		damage = 2
	}
	ctx.Damage += damage
	return nil
}
