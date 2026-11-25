package effects

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/items"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// Raging implements the effect-spawned feature that modifies combat behavior while a barbarian is raging.
// extended records whether Rage was extended during the owner's current turn.
type Raging struct {
	id       types.FeatureInstanceID
	classKey types.ClassKey
	extended bool
}

var (
	_ hooks.Activatable           = (*Raging)(nil)
	_ hooks.Dispel                = (*Raging)(nil)
	_ hooks.OnEvent               = (*Raging)(nil)
	_ hooks.ModifyIncomingDamage  = (*Raging)(nil)
	_ hooks.ModifyAttackingDamage = (*Raging)(nil)
)

// NewRaging creates a new Raging feature instance. A new Rage counts as
// extended so it lasts through the end of the turn it starts on.
func NewRaging(ctx feature.Ctx) feature.Feature {
	return &Raging{
		id:       ctx.InstanceID(),
		classKey: ctx.ClassKey,
		extended: true,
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

// Dispel returns a non-zero result if Rage was not extended this turn.
func (f *Raging) Dispel(_ *hooks.TurnCtx) hooks.DispelResult {
	if !f.extended {
		return hooks.DispelResult{
			FeatureInstanceID: f.id,
			Reason:            "rage not extended",
		}
	}
	return hooks.DispelResult{}
}

// OnEvent maintains Rage. The owner's turn start clears the extension, an
// attack by the owner extends it, and donning Heavy armor ends it at once.
func (f *Raging) OnEvent(ctx *hooks.EventCtx) []events.Event {
	owner := ctx.Owner.ID()
	if reason, ok := ownerIncapacitated(ctx); ok {
		return []events.Event{events.ExpireEffect{
			TargetID:         owner,
			SpawnedFeatureID: f.id,
			Reason:           reason,
		}}
	}
	switch ev := ctx.Event.(type) {
	case events.TurnStarted:
		if ev.ActorID == owner {
			f.extended = false
		}
	case events.Attack:
		if ev.AttackerID == owner {
			f.extended = true
		}
	case events.EquipItem:
		if ev.TargetID != owner {
			return nil
		}
		if armor, ok := items.AsArmor(ev.Item); ok && armor.Category() == types.ArmorCategoryHeavy {
			return []events.Event{events.ExpireEffect{
				TargetID:         owner,
				SpawnedFeatureID: f.id,
				Reason:           "donned heavy armor",
			}}
		}
	}
	return nil
}

// ActivationSpec offers the Bonus Action extension of an active Rage.
func (f *Raging) ActivationSpec(_ types.ActorIdentity) hooks.ActivationSpec {
	return hooks.ActivationSpec{
		Key:  f.id,
		Name: "Extend Rage",
		Cost: types.CostBonusAction,
		Target: targeting.TargetSpec{
			Mode:   targeting.TargetSelf,
			Filter: targeting.FilterSelf,
		},
		Description: "Spend a Bonus Action to keep raging through the end of your next turn",
		Tags:        types.Tags{},
	}
}

// CanActivate returns an error if Rage is already extended this turn.
func (f *Raging) CanActivate(_ *hooks.ActivationCtx) error {
	if f.extended {
		return fmt.Errorf("raging: already extended this turn")
	}
	return nil
}

// Activate costs a Bonus Action and spends no rage use.
func (f *Raging) Activate(_ *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	return hooks.ActivationResult{Cost: types.CostBonusAction}, nil
}

// Use extends Rage. It runs from the ActivateFeature reducer.
func (f *Raging) Use(_ *hooks.UseCtx) {
	f.extended = true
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
		"extended": {
			Default: f.extended,
			Hint:    types.HintBool,
			Get:     func() any { return f.extended },
			Set:     func(v any) { f.extended = v.(bool) },
		},
	}

	return params
}
