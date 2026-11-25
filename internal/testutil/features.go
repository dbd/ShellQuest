package testutil

import (
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// StubFeature is a minimal feature.Feature implementation for tests.
// Embed it in more specific stubs to satisfy the feature.Feature interface.
type StubFeature struct {
	FeatureID  types.FeatureInstanceID
	FeatureKey types.FeatureKey
}

func (s *StubFeature) ID() types.FeatureInstanceID { return s.FeatureID }
func (s *StubFeature) Type() types.FeatureKey      { return s.FeatureKey }
func (s *StubFeature) Name() string                { return string(s.FeatureKey) }
func (s *StubFeature) ToParams() types.Params      { return nil }

// StubBeforeAttack implements hooks.BeforeAttack.
// If Cancel is true, sets actx.Cancel before returning. HitBonus is added to
// the attack roll.
type StubBeforeAttack struct {
	StubFeature
	Err      error
	Cancel   bool
	HitBonus int
}

func (s *StubBeforeAttack) BeforeAttack(ctx *hooks.AttackCtx) error {
	if s.Cancel {
		ctx.Cancel = true
	}
	if s.HitBonus != 0 {
		ctx.Roll.AddFlatBonus(s.HitBonus)
	}
	return s.Err
}

// StubModifyAC implements hooks.ModifyAC by overriding the AC.
type StubModifyAC struct {
	StubFeature
	AC int
}

func (s *StubModifyAC) ModifyAC(actx *hooks.ArmorClassCtx) error {
	actx.AC = s.AC
	return nil
}

// StubOnHit implements hooks.OnHit.
type StubOnHit struct {
	StubFeature
	Err error
}

func (s *StubOnHit) OnHit(ctx *hooks.AttackCtx) error { return s.Err }

// StubBeforeDamage implements hooks.BeforeDamage.
// If Cancel is true, sets dctx.Cancel before returning.
type StubBeforeDamage struct {
	StubFeature
	Err    error
	Cancel bool
}

func (s *StubBeforeDamage) BeforeDamage(ctx *hooks.DamageCtx) error {
	if s.Cancel {
		ctx.Cancel = true
	}
	return s.Err
}

// StubAfterDamage implements hooks.AfterDamage.
type StubAfterDamage struct {
	StubFeature
	Err error
}

func (s *StubAfterDamage) AfterDamage(ctx *hooks.DamageCtx) error { return s.Err }

// StubModifyAttackingDamage implements hooks.ModifyAttackingDamage.
// If ConvertTo is set, applies it to dctx.ConvertTo.
type StubModifyAttackingDamage struct {
	StubFeature
	Err       error
	ConvertTo types.DamageType
}

func (s *StubModifyAttackingDamage) ModifyAttackingDamage(ctx *hooks.DamageCtx) error {
	if s.ConvertTo != "" {
		ctx.ConvertTo = s.ConvertTo
	}
	return s.Err
}

// StubModifyIncomingDamage implements hooks.ModifyIncomingDamage.
type StubModifyIncomingDamage struct {
	StubFeature
	Err error
}

func (s *StubModifyIncomingDamage) ModifyIncomingDamage(ctx *hooks.DamageCtx) error {
	return s.Err
}

// StubActivatable implements hooks.Activatable for testing activation paths.
type StubActivatable struct {
	StubFeature
	CanActivateErr error
	ActivateResult hooks.ActivationResult
	ActivateErr    error
}

func (s *StubActivatable) ActivationSpec(_ types.ActorIdentity) hooks.ActivationSpec {
	return hooks.ActivationSpec{}
}
func (s *StubActivatable) CanActivate(_ *hooks.ActivationCtx) error { return s.CanActivateErr }
func (s *StubActivatable) Activate(_ *hooks.ActivationCtx) (hooks.ActivationResult, error) {
	return s.ActivateResult, s.ActivateErr
}
func (s *StubActivatable) Use(_ *hooks.UseCtx) {}

// StubDispel implements hooks.Dispel. It records the TurnCtx of its last call
// and never dispels.
type StubDispel struct {
	StubFeature
	Got *hooks.TurnCtx
}

func (s *StubDispel) Dispel(ctx *hooks.TurnCtx) hooks.DispelResult {
	got := *ctx
	s.Got = &got
	return hooks.DispelResult{}
}
