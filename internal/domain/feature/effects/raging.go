package effects

import (
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Raging implements the effect-spawned feature that modifies combat behavior while a barbarian is raging.
type Raging struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey

	// state
	targeted bool
	attacked bool
}

var (
	_ hooks.Dispel                = (*Raging)(nil)
	_ hooks.ModifyIncomingDamage  = (*Raging)(nil)
	_ hooks.ModifyAttackingDamage = (*Raging)(nil)
)

// NewRaging creates a new Raging feature instance
func NewRaging(ctx feature.Ctx) feature.Feature {
	return &Raging{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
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

// ClassKey returns the class key
func (f *Raging) ClassKey() types.ClassKey {
	return f.classKey
}

// Dispel returns a non-zero result if raging should end because the actor
// neither attacked nor was attacked this turn.
func (f *Raging) Dispel(ctx *hooks.TurnCtx) hooks.DispelResult {
	if !ctx.WasTargeted && !ctx.UsedAttack {
		return hooks.DispelResult{
			FeatureInstanceID: f.id,
			Reason:            "did not attack or be attacked",
		}
	}
	return hooks.DispelResult{}
}

// ModifyIncomingDamage halves bludgeoning, piercing, and slashing damage while raging.
func (f *Raging) ModifyIncomingDamage(ctx *hooks.DamageCtx) error {
	if slices.Contains([]types.DamageType{types.DamageBludgeoning, types.DamagePiercing, types.DamageSlashing}, ctx.DamageType) {
		ctx.ActualDamage = ctx.ActualDamage / 2
	}
	return nil
}

// ModifyAttackDamage adds the rage damage bonus to outgoing attacks, scaled by class level.
func (f *Raging) ModifyAttackingDamage(ctx *hooks.DamageCtx) error {
	cl := ctx.Attacker.ClassLevel(f.classKey)
	damage := (cl / 8) + 2
	if cl == 8 {
		damage = 2
	}
	ctx.Damage += damage
	return nil
}

func (f *Raging) ToParams() types.Params {
	idSet := func(v any) {
		id := types.FeatureInstanceID(v.(uint64))
		if id == types.InvalidFeatureInstanceID || v == 0 {
			id = types.NewFeatureInstanceID()
		}
		f.id = id
	}
	params := types.Params{
		"id": {
			Default: uint64(f.id),
			Hint:    types.HintID,
			Get:     func() any { return uint64(f.id) },
			Set:     idSet,
		},
		"class": {
			Default: string(f.classKey),
			Hint:    types.HintString,
			Get:     func() any { return f.classKey },
			Set:     func(v any) { f.classKey = types.ClassKeyFromString(v.(string)) },
		},
		"targeted": {
			Default: false,
			Hint:    types.HintBool,
			Get:     func() any { return f.targeted },
			Set:     func(v any) { f.targeted = v.(bool) },
		},
		"attacked": {
			Default: false,
			Hint:    types.HintBool,
			Get:     func() any { return f.attacked },
			Set:     func(v any) { f.attacked = v.(bool) },
		},
	}

	return params
}
