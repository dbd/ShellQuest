package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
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
		events.Targeted{SourceActorID: intent.AttackerID, TargetActorID: intent.DefenderID},
		events.Attack{AttackerID: intent.AttackerID, DefenderID: intent.DefenderID},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: cost},
		events.TurnBudgetSpent{ActorID: intent.AttackerID, Cost: types.CostAttack},
	}
	defender, ok := ctx.CombatantLookup(intent.DefenderID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup attacker: %d", intent.AttackerID)
	}
	span, end := ctx.Sink.BeginSpan(NewAttackEvent(attacker.ID(), defender.ID()))
	ctx.Sink = span
	defer end(nil)
	actx := hooks.NewAttackCtx(attacker, defender, ctx.RNG)

	if err := executeBeforeAttack(ctx, actx, attacker); err != nil {
		return nil, err
	}

	if actx.Cancel {
		ctx.Sink.Emit(&trace.EventRaw{
			Name: "attack cancelled",
			Fields: map[string]any{
				"cancelled": actx.CancelReason,
			},
		})
		return nil, fmt.Errorf("cancelled")
	}

	// Phase 2: Resolve Attack using roll system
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

	rollCtx := roll.NewContext(types.RollTypeAttack, ctx.RNG)
	w := attacker.EquippedWeapon()
	if w == nil {
		return nil, fmt.Errorf("attacker has no weapon")
	}
	ctx.Sink.Emit(&trace.EventRaw{
		Name: "attacker weapon",
		Fields: map[string]any{
			"w.Name":       w.Name(),
			"w.BaseDamage": w.BaseDamage(),
		},
	})
	rollCtx.StatModifier = rules.AttackBonus(attacker, w.Tags(), true)
	rollCtx.FlatBonus = actx.HitBonus

	rollCtx.DC = defenderAC

	ctrl, ok := ctx.ControllerLookup(attacker.ID())
	var hrctx hooks.RollCtx
	if !ok {
		ctx.Sink.Emit(trace.ErrorEvent("failed to lookup controller", nil))
	} else {
		hrctx = hooks.RollCtx{RollCtx: rollCtx, ShouldReroll: ctrl.Reroll}
	}

	if ctrl != nil {
		for _, h := range attacker.BeforeRollHooks() {
			h.BeforeRoll(&hrctx)
		}
		for _, h := range defender.BeforeRollHooks() {
			h.BeforeRoll(&hrctx)
		}
		for _, h := range attacker.ModifyRollHooks() {
			h.ModifyRoll(&hrctx)
		}
	}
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

	if ctrl != nil {
		for _, h := range attacker.AfterRollHooks() {
			h.AfterRoll(&hrctx)
		}
	}
	if rollCtx.Rerolled {
		ctx.Sink.Emit(NewAttackRollEvent(
			attacker.ID(),
			defender.ID(),
			rollCtx.RawRoll,
			rollCtx.StatModifier,
			rollCtx.DC,
			rollCtx.Success,
			rollCtx.Rerolled,
			rollCtx.RerolledTrigger,
		))
	}

	// Transfer roll results to attack context
	actx.RollTotal = rollCtx.Total
	actx.Hit = rollCtx.Success || rollCtx.Natural20 // Natural 20 always hits
	actx.RawRoll = rollCtx.RawRoll
	actx.Natural20 = rollCtx.Natural20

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
			d := dctx.BaseDamage + dctx.Damage
			dctx.ActualDamage = dctx.BaseDamage + dctx.Damage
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
			ctx.Sink.Emit(NewDamageEvent(intent.DefenderID, d, dctx.ActualDamage))
			dctx.ActualDamage = dctx.BaseDamage + dctx.Damage
			evts = append(evts, events.DealDamage{
				AttackerID: intent.AttackerID,
				DefenderID: intent.DefenderID,
				Amount:     dctx.ActualDamage,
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
