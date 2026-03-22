package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveAttackIntent(ctx Ctx, intent intent.IntentAttack) ([]events.Event, error) {
	var evts []events.Event
	cost := intent.Cost
	if cost <= 0 {
		// Default to action until there is evidence that there
		// are free attacks
		cost = types.CostAction
	}
	attacker, ok := ctx.CombatantLookup(intent.AttackerID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup attacker: %d", intent.AttackerID)
	}
	if !rules.HasAction(attacker) || !rules.HasAttack(attacker) {
		return evts, fmt.Errorf("out of actions/attacks")
	}
	evts = []events.Event{
		events.Attack{AttackerID: intent.AttackerID, DefenderID: intent.DefenderID},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: cost},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: types.CostAttack},
	}
	defender, ok := ctx.CombatantLookup(intent.DefenderID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup attacker: %d", intent.AttackerID)
	}
	actx := hooks.NewAttackCtx(attacker, defender, ctx.RNG)

	if err := executeBeforeAttack(ctx, actx, attacker); err != nil {
		return nil, err
	}

	if actx.Cancel {
		return nil, fmt.Errorf("cancelled")
	}

	// Phase 2: Resolve Attack using roll system
	defenderAC := rules.AC(defender)

	rollCtx := roll.NewContext(attacker, roll.TypeAttack, ctx.RNG)
	rollCtx.StatModifier = rules.Modifier(attacker, types.Strength)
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
		dctx := hooks.NewDamageCtxFromAttack(actx, intent.BaseDamage)
		dctx.DamageType = intent.DamageType
		if err := executeOnHit(ctx, actx, attacker); err != nil {
			return nil, err
		}
		if err := executeBeforeDamage(ctx, dctx, attacker); err != nil {
			return nil, err
		}
		if !dctx.Cancel {
			if err := executeModifyDamage(ctx, dctx, attacker, defender); err != nil {
				return nil, err
			}
			if err := executeAfterDamage(ctx, dctx, attacker); err != nil {
				return nil, err
			}
			finalType := dctx.DamageType
			if dctx.ConvertTo != "" {
				finalType = dctx.ConvertTo
			}
			evts = append(evts, events.DealDamage{
				AttackerID: intent.AttackerID,
				DefenderID: intent.DefenderID,
				Amount:     dctx.Damage,
				DamageType: finalType,
			})
		}
	}

	return evts, nil
}

// executeBeforeAttack runs BeforeAttack hooks from cached slice
func executeBeforeAttack(ctx Ctx, actx *hooks.AttackCtx, attacker Combatant) error {
	for _, h := range attacker.BeforeAttackHooks() {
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
	for _, h := range attacker.OnHitHooks() {
		if err := h.OnHit(actx); err != nil {
			return err
		}
	}
	return nil
}

// executeOnHit runs OnHit hooks from cached slice
func executeBeforeDamage(ctx Ctx, dctx *hooks.DamageCtx, attacker Combatant) error {
	for _, h := range attacker.BeforeDamageHooks() {
		if err := h.BeforeDamage(dctx); err != nil {
			return err
		}
	}
	return nil
}

// executeOnHit runs OnHit hooks from cached slice
func executeModifyDamage(ctx Ctx, dctx *hooks.DamageCtx, attacker, defender Combatant) error {
	for _, h := range attacker.ModifyAttackingDamageHooks() {
		if err := h.ModifyAttackingDamage(dctx); err != nil {
			return err
		}
	}
	for _, h := range defender.ModifyIncomingDamageHooks() {
		if err := h.ModifyIncomingDamage(dctx); err != nil {
			return err
		}
	}
	return nil
}

// executeOnHit runs OnHit hooks from cached slice
func executeAfterDamage(ctx Ctx, dctx *hooks.DamageCtx, attacker Combatant) error {
	for _, h := range attacker.AfterDamageHooks() {
		if err := h.AfterDamage(dctx); err != nil {
			return err
		}
	}
	return nil
}
