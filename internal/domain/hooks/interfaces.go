package hooks

import "github.com/dbd/ShellQuest/internal/domain/types"

type TurnActor interface {
	ID() types.ActorID
	BaseMove() types.DistanceFeet
}

type BeforeAction interface {
	BeforeAction(ctx *ActionCtx) error
}

type AfterAction interface {
	AfterAction(ctx *ActionCtx) error
}

type ModifyTurnBudget interface {
	ModifyTurnBudget(ctx *TurnCtx) error
}

type BeforeAttack interface {
	BeforeAttack(ctx *AttackCtx) error
}

type OnHit interface {
	OnHit(ctx *AttackCtx) error
}

type BeforeDamage interface {
	BeforeDamage(ctx *DamageCtx) error
}

type AfterDamage interface {
	AfterDamage(ctx *DamageCtx) error
}

type ModifyDamage interface {
	ModifyDamage(ctx *DamageCtx) error
}

type OnTurnStart interface {
	OnTurnStart(ctx *TurnCtx) error
}

type OnTurnEnd interface {
	OnTurnEnd(ctx *TurnCtx) error
}

type OnRest interface {
	OnRest(ctx *RestCtx) error
}

type OnKill interface {
	OnKill(ctx *KillCtx) error
}

type BeforeTarget interface {
	BeforeTarget(ctx *TargetCtx) error
}

type Activatable interface {
	ActivationSpec(a types.ActorIdentity) ActivationSpec
	CanActivate(ctx *ActivationCtx) error
	Activate(ctx *ActivationCtx) (ActivationResult, error)
}
