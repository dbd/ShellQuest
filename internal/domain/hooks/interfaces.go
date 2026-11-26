package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type TurnActor interface {
	ID() types.ActorID
	Movement() types.DistanceFeet
}

type Feature interface {
	// Minimal feature interface
	ID() types.FeatureInstanceID
}

type BeforeAction interface {
	Feature
	BeforeAction(ctx *ActionCtx) error
}

type AfterAction interface {
	Feature
	AfterAction(ctx *ActionCtx) error
}

type ModifyTurnBudget interface {
	Feature
	ModifyTurnBudget(ctx *TurnCtx) error
}

type BeforeAttack interface {
	Feature
	BeforeAttack(ctx *AttackCtx) error
}

type OnHit interface {
	Feature
	OnHit(ctx *AttackCtx) error
}

type BeforeDamage interface {
	Feature
	BeforeDamage(ctx *DamageCtx) error
}

type AfterDamage interface {
	Feature
	AfterDamage(ctx *DamageCtx) error
}

type ModifyIncomingDamage interface {
	Feature
	ModifyIncomingDamage(ctx *DamageCtx) error
}

type ModifyAttackingDamage interface {
	Feature
	ModifyAttackingDamage(ctx *DamageCtx) error
}

type OnTurnStart interface {
	Feature
	OnTurnStart(ctx *TurnCtx) error
}

type OnTurnEnd interface {
	Feature
	OnTurnEnd(ctx *TurnCtx) error
}

type OnRest interface {
	Feature
	OnRest(ctx *RestCtx) error
}

type OnKill interface {
	Feature
	OnKill(ctx *KillCtx) error
}

type BeforeTarget interface {
	Feature
	BeforeTarget(ctx *TargetCtx) error
}

type Activatable interface {
	Feature
	ActivationSpec(a types.ActorIdentity) ActivationSpec
	CanActivate(ctx *ActivationCtx) error
	Activate(ctx *ActivationCtx) (ActivationResult, error)
	Use(ctx *UseCtx)
}

type Dispel interface {
	Feature
	Dispel(ctx *TurnCtx) DispelResult
}

// OnEvent observes every event after its reducer has run. Handlers run inside
// the reducer: they may change state the feature owns and return follow-up
// events, but never roll, prompt or route intents. An observed event is an
// instruction that was processed, not proof that it changed state; read the
// resulting state through ctx.Owner when the outcome matters.
type OnEvent interface {
	Feature
	OnEvent(ctx *EventCtx) []events.Event
}

// Reaction is a feature usable as a reaction. CanReact returns an error when
// the feature's own condition isn't met; the caller checks the reactor's
// reaction budget (rules.HasReaction) first, so CanReact never does.
type Reaction interface {
	Feature
	ReactionSpec() ReactionSpec
	CanReact(ctx *ReactionCtx) error
	React(ctx *ReactionCtx) (ReactionResult, error)
}

type ModifyAC interface {
	Feature
	ModifyAC(actx *ArmorClassCtx) error
}

type ConcentrationCheck interface {
	Feature
	ConcentrationCheck(ctx *ConcentrationCheckCtx)
}
