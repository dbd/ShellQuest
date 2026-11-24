package resolve

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func newRollContext(ctx Ctx, rollType types.RollType, rng roll.Rng, actors ...Roller) *roll.Context {
	return newRollContextWith(ctx, rollType, rng, "", actors...)
}

func newSavingThrowRollContext(ctx Ctx, rng roll.Rng, st *types.SavingThrow, actors ...Roller) *roll.Context {
	return newRollContextWith(ctx, types.RollTypeSavingThrow, rng, st.Against, actors...)
}

func newRollContextWith(ctx Ctx, rollType types.RollType, rng roll.Rng, against types.EffectType, actors ...Roller) *roll.Context {
	rctx := roll.NewContext(rollType, rng)
	if len(actors) == 0 {
		return rctx
	}
	rctx.RollerID = actors[0].ID()
	for _, a := range actors {
		hctx := hooks.RollContext{
			RollCtx: rctx,
			Actor:   a,
			Against: against,
		}
		ctrl, ok := ctx.ControllerLookup(a.ID())
		if ok {
			hctx.Prompter = ctrl
		}
		hs := a.Hooks()
		for _, h := range hooks.Of[hooks.BeforeRoll](hs) {
			rctx.BeforeHooks = append(rctx.BeforeHooks, h.BeforeRoll(&hctx))
		}
		for _, h := range hooks.Of[hooks.ModifyRoll](hs) {
			rctx.ModifyHooks = append(rctx.ModifyHooks, h.ModifyRoll(&hctx))
		}
		for _, h := range hooks.Of[hooks.AfterRoll](hs) {
			rctx.AfterHooks = append(rctx.AfterHooks, h.AfterRoll(&hctx))
		}
	}
	return rctx
}

func rollAttack(ctx Ctx, attacker, target Combatant, rollType types.RollType, attackerClass *class.ClassSpec) (*hooks.AttackCtx, error) {
	// 1. Create attack context and run BeforeAttack hooks
	attackerHooks := attacker.Hooks()
	targetHooks := target.Hooks()
	actx := hooks.NewAttackCtx(attacker, target, ctx.RNG)
	if err := executeBeforeAttack(ctx, actx, attacker, attackerHooks); err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("handleAttackRoll: BeforeAttack hook failed", err))
		return actx, err
	}
	if actx.Cancel {
		ctx.Sink.Emit(&trace.EventRaw{Name: "attack cancelled", Fields: map[string]any{"reason": actx.CancelReason}})
		return actx, fmt.Errorf("attack cancelled: %s", actx.CancelReason)
	}

	// 2. Resolve target AC
	hactx := hooks.ArmorClassCtx{
		HasArmor:  target.EquippedArmor() != nil,
		HasShield: target.EquippedShield() != nil,
		Stats:     target.Stats(),
	}
	for _, h := range hooks.Of[hooks.ModifyAC](targetHooks) {
		if err := h.ModifyAC(&hactx); err != nil {
			ctx.Sink.Emit(trace.ErrorEvent("handleAttackRoll: ModifyAC hook failed", err))
			return actx, err
		}
	}
	defenderAC := rules.AC(target, rules.ArmorClassCtx(hactx))

	rollCtx := newRollContext(ctx, types.RollTypeAttack, ctx.RNG, attacker, target)
	switch rollType {
	case types.RollTypeSpellAttack:
		rollCtx.StatModifier = rules.SpellAttackBonus(attacker, attackerClass.SpellcastingProfile.Ability)
	case types.RollTypeAttack:
		w := attacker.EquippedWeapon()
		if w == nil {
			return actx, fmt.Errorf("attacker has no weapon")
		}
		rollCtx.StatModifier = rules.AttackBonus(attacker, w.Tags(), rules.IsProficientWithAny(attacker, w.Tags()))
		if a := attacker.EquippedArmor(); a != nil && !rules.IsProficientWithAny(attacker, a.Tags()) {
			rollCtx.Disadvantage = true
		}
	}

	rollCtx.FlatBonus = actx.HitBonus
	rollCtx.DC = defenderAC

	// 4. Roll D20
	rollCtx.RollD20()
	ctx.Sink.Emit(NewAttackRollEvent(
		attacker.ID(), target.ID(),
		rollCtx.RawRoll, rollCtx.StatModifier, rollCtx.DC,
		rollCtx.Success, rollCtx.Rerolled, rollCtx.RerolledTrigger,
	))

	actx.RollTotal = rollCtx.Total
	actx.Hit = rollCtx.Success || rollCtx.Natural20
	actx.RawRoll = rollCtx.RawRoll
	actx.Natural20 = rollCtx.Natural20

	if actx.Hit {
		if err := executeOnHit(ctx, actx, attacker, attackerHooks); err != nil {
			ctx.Sink.Emit(trace.ErrorEvent("onHit hook failed", err))
			return actx, err
		}
	}

	return actx, nil

}

func rollDamage(ctx Ctx, attacker, target Combatant, dctx *hooks.DamageCtx) ([]events.Event, error) {
	var evts []events.Event
	attackerHooks := attacker.Hooks()
	targetHooks := target.Hooks()

	if err := executeBeforeDamage(ctx, dctx, attacker, attackerHooks); err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("beforeDamage hook failed", err))
		return evts, err
	}

	if dctx.Cancel {
		ctx.Sink.Emit(&trace.EventRaw{Name: "attack cancelled", Fields: map[string]any{"reason": dctx.CancelReason}})
		return evts, fmt.Errorf("damage cancelled: %s", dctx.CancelReason)
	}

	dctx.ActualDamage = dctx.BaseDamage + dctx.Damage

	if err := executeModifyDamage(ctx, dctx, attacker, attackerHooks, targetHooks); err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("modifyDamage hook failed", err))
		return evts, err
	}
	if err := executeAfterDamage(dctx, attackerHooks); err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("afterDamage hook failed", err))
		return evts, err
	}

	finalType := dctx.DamageType
	if dctx.ConvertTo != "" {
		finalType = dctx.ConvertTo
	}

	dctx.ActualDamage = dctx.BaseDamage + dctx.Damage
	ctx.Sink.Emit(NewDamageEvent(target.ID(), dctx.Rolls, dctx.Dice, dctx.BaseDamage, dctx.BaseDamage+dctx.Damage, dctx.ActualDamage))

	evts = append(evts, events.DealDamage{
		AttackerID: attacker.ID(),
		DefenderID: target.ID(),
		Amount:     dctx.ActualDamage,
		DamageType: finalType,
	})

	// 8. Concentration check on target
	for _, hook := range hooks.Of[hooks.ConcentrationCheck](targetHooks) {
		ccRollCtx := newRollContext(ctx, types.RollTypeConcentrationCheck, ctx.RNG, target)
		ccCtx := &hooks.ConcentrationCheckCtx{
			ActualDamage: dctx.ActualDamage,
			Roll:         ccRollCtx,
			Actor:        target,
		}
		hook.ConcentrationCheck(ccCtx)
		if ccCtx.Failed {
			evts = append(evts, events.ExpireEffect{
				TargetID:       target.ID(),
				EffectType:     types.EffectConcentrating,
				CastInstanceID: ccCtx.CastInstanceID,
			})
		}
	}
	return evts, nil
}

// executeBeforeAttack runs the attacker's BeforeAttack hooks.
func executeBeforeAttack(ctx Ctx, actx *hooks.AttackCtx, attacker Combatant, attackerHooks []hooks.Feature) error {
	for _, h := range hooks.Of[hooks.BeforeAttack](attackerHooks) {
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

// executeOnHit runs the attacker's OnHit hooks.
func executeOnHit(ctx Ctx, actx *hooks.AttackCtx, attacker Combatant, attackerHooks []hooks.Feature) error {
	for _, h := range hooks.Of[hooks.OnHit](attackerHooks) {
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

// executeBeforeDamage runs the attacker's BeforeDamage hooks.
func executeBeforeDamage(ctx Ctx, dctx *hooks.DamageCtx, attacker Combatant, attackerHooks []hooks.Feature) error {
	for _, h := range hooks.Of[hooks.BeforeDamage](attackerHooks) {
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

// executeModifyDamage runs the attacker's ModifyAttackingDamage hooks, then the
// defender's ModifyIncomingDamage hooks.
func executeModifyDamage(ctx Ctx, dctx *hooks.DamageCtx, attacker Combatant, attackerHooks, defenderHooks []hooks.Feature) error {
	for _, h := range hooks.Of[hooks.ModifyAttackingDamage](attackerHooks) {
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
	for _, h := range hooks.Of[hooks.ModifyIncomingDamage](defenderHooks) {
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

// executeAfterDamage runs the attacker's AfterDamage hooks.
func executeAfterDamage(dctx *hooks.DamageCtx, attackerHooks []hooks.Feature) error {
	for _, h := range hooks.Of[hooks.AfterDamage](attackerHooks) {
		if err := h.AfterDamage(dctx); err != nil {
			return err
		}
	}
	return nil
}
