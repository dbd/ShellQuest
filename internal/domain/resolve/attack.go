package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/roll"
)

func ResolveAttackIntent(ctx Ctx, intent intent.IntentAttack) ([]events.Event, error) {
	attacker, ok := ctx.ActorLookup(intent.AttackerID)
	if !ok {
		return nil, fmt.Errorf("Failed to lookup attacker: %d", intent.AttackerID)
	}
	defender, ok := ctx.ActorLookup(intent.DefenderID)
	if !ok {
		return nil, fmt.Errorf("Failed to lookup attacker: %d", intent.AttackerID)
	}
	actx := hooks.NewAttackCtx(attacker, defender, ctx.RNG)

	if err := executeBeforeAttack(ctx, actx, attacker); err != nil {
		return nil, err
	}

	if actx.Cancel {
		return nil, fmt.Errorf("cancelled")
	}

	// Phase 2: Resolve Attack using roll system
	defenderAC := defender.AC()

	rollCtx := roll.NewContext(attacker, roll.TypeAttack, ctx.RNG)
	rollCtx.StatModifier = attacker.Modifier(attacker.Stats().Str)
	rollCtx.FlatBonus = actx.HitBonus
	rollCtx.DC = defenderAC

	rollResult := roll.ExecuteD20(rollCtx)

	// Transfer roll results to attack context
	actx.RollTotal = rollResult.Total
	actx.Hit = rollResult.Success || rollResult.Natural20 // Natural 20 always hits
	actx.RawRoll = rollResult.RawRoll
	actx.Natural20 = rollResult.Natural20

	// Phase 3: OnHit (if hit)
	if actx.Hit {
		if err := executeOnHit(ctx, actx, attacker); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

// executeBeforeAttack runs BeforeAttack hooks from cached slice
func executeBeforeAttack(ctx Ctx, actx *hooks.AttackCtx, attacker Combatant) error {
	for _, h := range attacker.Features().BeforeAttack {
		if err := h.BeforeAttack(actx); err != nil {
			return err
		}
		if actx.Cancel {
			break
		}
	}
	return nil
}

// executeOnHit runs OnHit hooks from cached slice
func executeOnHit(ctx Ctx, actx *hooks.AttackCtx, attacker Combatant) error {
	for _, h := range attacker.Features().OnHit {
		if err := h.OnHit(actx); err != nil {
			return err
		}
	}
	return nil
}
