package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func ResolveAttackIntent(ctx Ctx, intent intent.IntentAttack) ([]events.Event, error) {
	var evts []events.Event
	// PHASE 1: Basic setup
	// 1. Lookup actors
	attacker, ok := ctx.CombatantLookup(intent.AttackerID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup attacker: %d", intent.AttackerID)
	}
	if !rules.HasAction(attacker) || !rules.HasAttack(attacker) {
		return evts, fmt.Errorf("out of actions/attacks")
	}
	defender, ok := ctx.CombatantLookup(intent.DefenderID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup attacker: %d", intent.AttackerID)
	}

	// 2. Start a span for all the log messages
	span, end := ctx.Sink.BeginSpan(NewAttackEvent(attacker.ID(), defender.ID()))
	ctx.Sink = span
	defer end(nil)

	// 3. Create hooks.AttackCtx
	actx := hooks.NewAttackCtx(attacker, defender, ctx.RNG)

	// 4. BeforeAttack hooks for the attacker
	if err := executeBeforeAttack(ctx, actx, attacker); err != nil {
		return nil, err
	}

	// 5. Return if cancelled
	if actx.Cancel {
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "attack cancelled",
			Fields: map[string]any{
				"cancelled": actx.CancelReason,
			},
		})
		return nil, fmt.Errorf("cancelled")
	}

	// 6: Check cost
	cost := intent.Cost
	if cost <= 0 {
		// Default to action until there is evidence that there
		// are free attacks
		cost = types.CostAction
	}

	// 7: Base events
	evts = []events.Event{
		events.Targeted{SourceActorID: intent.AttackerID, TargetActorID: intent.DefenderID},
		events.Attack{AttackerID: intent.AttackerID, DefenderID: intent.DefenderID},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: cost},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: types.CostAttack},
	}

	// PHASE 2: The actual attacking
	// 1: Resolve the defenders AC
	hactx := hooks.ArmorClassCtx{
		HasArmor:  defender.EquippedArmor() != nil,
		HasShield: defender.EquippedShield() != nil,
		Stats:     defender.Stats(),
	}
	for _, h := range defender.ModifyACHooks() {
		if err := h.ModifyAC(&hactx); err != nil {
			return []events.Event{}, err
		}
	}
	defenderAC := rules.AC(defender, rules.ArmorClassCtx(hactx))

	// 2. Create the roll.RollCtx for roll hooks
	ctrl, ok := ctx.ControllerLookup(attacker.ID())
	var rerollFunc func(string) bool
	if !ok {
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup controller", nil))
	} else {
		rerollFunc = ctrl.Reroll
	}
	rollCtx := newRollContext(types.RollTypeAttack, ctx.RNG, rerollFunc, attacker, defender)

	// 3. Determine attacker bonus based on weapon
	w := attacker.EquippedWeapon()
	if w == nil {
		return nil, fmt.Errorf("attacker has no weapon")
	}
	rollCtx.StatModifier = rules.AttackBonus(attacker, w.Tags(), true)
	rollCtx.FlatBonus = actx.HitBonus

	rollCtx.DC = defenderAC

	// 4. Roll the actual D20 now that pre-roll modifications are done
	rollCtx.RollD20()
	ctx.Sink.Emit(NewAttackRollEvent(
		attacker.ID(),
		defender.ID(),
		rollCtx.RawRoll,
		rollCtx.StatModifier,
		rollCtx.DC,
		rollCtx.Success,
		false,
		"",
	))

	// 5. Transfer roll results to attack context
	actx.RollTotal = rollCtx.Total
	actx.Hit = rollCtx.Success || rollCtx.Natural20 // Natural 20 always hits
	actx.RawRoll = rollCtx.RawRoll
	actx.Natural20 = rollCtx.Natural20

	// PHASE 3: The hit
	if actx.Hit {
		// 1. Create the damage context using the attack context
		dctx := hooks.NewDamageCtxFromAttack(actx, intent.BaseDamage)
		dctx.DamageType = intent.DamageType

		// 2. Dead code?
		if err := executeOnHit(ctx, actx, attacker); err != nil {
			return nil, err
		}

		// 3. Weapons roll their damage die
		if err := executeBeforeDamage(ctx, dctx, attacker); err != nil {
			return nil, err
		}

		if !dctx.Cancel {
			// 4. calculate the actual damage
			// this is duplicated for logging to see if things are halfed or doubled
			d := dctx.BaseDamage + dctx.Damage
			dctx.ActualDamage = dctx.BaseDamage + dctx.Damage

			// 5. Features modify incoming and attacking damage
			if err := executeModifyDamage(ctx, dctx, attacker, defender); err != nil {
				return nil, err
			}

			// 6. Any hooks for the attacker after they deal damage
			if err := executeAfterDamage(ctx, dctx, attacker); err != nil {
				return nil, err
			}
			finalType := dctx.DamageType
			if dctx.ConvertTo != "" {
				finalType = dctx.ConvertTo
			}
			ctx.Sink.Emit(NewDamageEvent(intent.DefenderID, d, dctx.ActualDamage))

			// 7. Update the actual damage one last time.
			dctx.ActualDamage = dctx.BaseDamage + dctx.Damage
			evts = append(evts, events.DealDamage{
				AttackerID: intent.AttackerID,
				DefenderID: intent.DefenderID,
				Amount:     dctx.ActualDamage,
				DamageType: finalType,
			})
			if defender.ConcentrationHook() != nil {
				hook := defender.ConcentrationHook()
				rollCtx := newRollContext(types.RollTypeConcentrationCheck, ctx.RNG, nil, defender)
				ccCtx := &hooks.ConcentrationCheckCtx{
					ActualDamage: dctx.ActualDamage,
					Roll:         rollCtx,
					Actor:        defender,
				}
				hook.ConcentrationCheck(ccCtx)
				if ccCtx.Failed {
					evts = append(evts, events.ExpireEffect{
						TargetID:       defender.ID(),
						EffectType:     types.EffectConcentrating,
						CastInstanceID: ccCtx.CastInstanceID,
					})

				}
			}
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
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "resolved BeforeAttack",
			Fields: map[string]any{
				"attacker": attacker,
				"actx":     actx,
				"f.id":     h.ID(),
			},
		})
	}
	return nil
}

// executeOnHit runs OnHit hooks from cached slice
func executeOnHit(ctx Ctx, actx *hooks.AttackCtx, attacker Combatant) error {
	for _, h := range attacker.OnHitHooks() {
		if err := h.OnHit(actx); err != nil {
			return err
		}
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "resolved OnHit",
			Fields: map[string]any{
				"attacker": attacker,
				"actx":     actx,
				"f.id":     h.ID(),
			},
		})
	}
	return nil
}

// executeOnHit runs OnHit hooks from cached slice
func executeBeforeDamage(ctx Ctx, dctx *hooks.DamageCtx, attacker Combatant) error {
	for _, h := range attacker.BeforeDamageHooks() {
		if err := h.BeforeDamage(dctx); err != nil {
			return err
		}
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "resolved BeforeDamage",
			Fields: map[string]any{
				"attacker": attacker,
				"f.id":     h.ID(),
			},
		})
	}
	return nil
}

// executeOnHit runs OnHit hooks from cached slice
func executeModifyDamage(ctx Ctx, dctx *hooks.DamageCtx, attacker, defender Combatant) error {
	for _, h := range attacker.ModifyAttackingDamageHooks() {
		if err := h.ModifyAttackingDamage(dctx); err != nil {
			return err
		}
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "resolved ModifyDamage",
			Fields: map[string]any{
				"attacker": attacker,
				"dctx":     dctx,
				"f.id":     h.ID(),
			},
		})
	}
	for _, h := range defender.ModifyIncomingDamageHooks() {
		if err := h.ModifyIncomingDamage(dctx); err != nil {
			return err
		}
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "resolved ModifyIncomingDamage",
			Fields: map[string]any{
				"damage": attacker,
				"dctx":   dctx,
				"f.id":   h.ID(),
			},
		})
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
