package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func ResolveAttackIntent(ctx Ctx, intent intent.IntentAttack) (Result, error) {
	// PHASE 1: Basic setup
	// 1. Lookup actors
	attacker, ok := ctx.CombatantLookup(intent.AttackerID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup attacker: %d", intent.AttackerID)
	}
	if !rules.HasAction(attacker) || !rules.HasAttack(attacker) {
		return Result{}, fmt.Errorf("out of actions/attacks")
	}
	defender, ok := ctx.CombatantLookup(intent.DefenderID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup attacker: %d", intent.AttackerID)
	}

	// 2. Log the attack inside the operation's span
	ctx.Sink.Emit(NewAttackEvent(attacker.ID(), defender.ID()))

	// 3. Create hooks.AttackCtx
	// 6: Check cost
	cost := intent.Cost
	if cost <= 0 {
		// Default to action until there is evidence that there
		// are free attacks
		cost = types.CostAction
	}

	// 7: Base events
	evts := []events.Event{
		events.Targeted{SourceActorID: intent.AttackerID, TargetActorID: intent.DefenderID},
		events.Attack{AttackerID: intent.AttackerID, DefenderID: intent.DefenderID},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: cost},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: types.CostAttack},
	}
	actx, hit, err := rollAttack(ctx, attacker, defender, types.RollTypeAttack, nil)
	if err != nil {
		return Result{}, err
	}

	// PHASE 3: The hit
	if !hit {
		return Result{Events: evts}, nil
	}
	// 1. Create the damage context using the attack context
	dctx := hooks.NewDamageCtxFromAttack(actx, intent.BaseDamage)
	dctx.DamageType = intent.DamageType
	dctx.Tags.Add(types.AttackWeapon)

	dmgEvents, err := rollDamage(ctx, attacker, defender, dctx)
	if err != nil {
		return Result{}, err
	}
	return Result{Events: append(evts, dmgEvents...)}, nil
}
