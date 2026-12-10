package hooks

import (
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type TurnActor interface {
	ID() types.ActorID
	Movement() types.DistanceFeet
	TurnBudget() types.TurnBudget
}

// UsageActor is an actor whose features can cover an action or movement
// beyond its turn's own.
type UsageActor interface {
	TurnActor
	Hooks() []Feature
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

// Activatable is a feature an actor activates. CanActivate returns the
// player-facing reason it can't be activated right now, or nil. It must be
// side-effect-free: it runs whenever options are listed and again during
// validation, so it never spends, rolls, prompts or changes feature state.
type Activatable interface {
	Usable
	ActivationSpec(a types.ActorIdentity) ActivationSpec
	CanActivate(ctx *ActivationCtx) error
	Activate(ctx *ActivationCtx) (ActivationResult, error)
}

// Usable is a feature that tracks its own uses. Use spends one; the reducer
// calls it when an ActivateFeature event names the feature.
type Usable interface {
	Feature
	Use(ctx *UseCtx)
}

// ModifyActionUsage is a feature that can cover an action beyond the turn's
// own, such as Extra Attack covering a second attack. ModifyActionUsage
// reports whether it covers action a now; Cost is what covering it costs. The
// check is side-effect-free: using the cover goes through Use.
type ModifyActionUsage interface {
	Usable
	ModifyActionUsage(ctx *TurnCtx, a types.ActionType) bool
	Cost() types.ActionCost
}

// ModifyMovementUsage is a feature that can cover movement beyond the turn's
// base movement, such as Dash. ModifyMovementUsage reports whether it covers
// the next tile now. The check is side-effect-free: using the cover goes
// through Use.
type ModifyMovementUsage interface {
	Usable
	ModifyMovementUsage(ctx *TurnCtx) bool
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

// Reaction is a feature usable as a reaction. Its contextual specs declare triggers
// and any spell cost; rules.ReactionEligibility checks those first, so
// CanReact returns an error only when the feature's own condition isn't met.
// The error is shown to the player, so it reads as a reason. CanReact must be
// side-effect-free: it runs while options are listed and again during
// validation, so it never spends, rolls, prompts or changes feature state.
type Reaction interface {
	Feature
	ReactionSpecs(ctx *ReactionCtx) []ReactionSpec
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
