package resolve

import (
	"fmt"
	"maps"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/rules"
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

// attackModifier sets the part of an attack roll that depends on the kind of
// attack, such as the stat modifier and disadvantage, before the d20 is rolled.
// weaponAttackModifier and spellAttackModifier are the two kinds.
type attackModifier func(*roll.Context) error

// rollAttack makes the attack roll shared by weapon and spell attacks. It runs
// the BeforeAttack hooks, applies modifier, and rolls against the defender's
// current AC. It returns Targeted and events.Attack carrying the roll, and
// schedules the attack-roll stage, which decides the hit after the attack's
// window and rolls dmg. It rolls no damage.
func rollAttack(ctx Ctx, attacker, defender Combatant, cost types.ActionCost, dmg intent.DamageSpec, modifier attackModifier) (Result, error) {
	rollCtx := newRollContext(ctx, types.RollTypeAttack, ctx.RNG, attacker, defender)
	actx := hooks.NewAttackCtx(attacker, defender, rollCtx, ctx.RNG)
	actx.Cost = cost
	if err := executeBeforeAttack(ctx, actx, attacker, attacker.Hooks()); err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("BeforeAttack hook failed", err))
		return Result{}, err
	}
	if actx.Cancel {
		ctx.Sink.Emit(&trace.EventRaw{Name: "attack cancelled", Fields: map[string]any{"reason": actx.CancelReason}})
		return Result{}, fmt.Errorf("attack cancelled: %s", actx.CancelReason)
	}
	hactx := hooks.ArmorClassCtx{
		HasArmor:  defender.EquippedArmor() != nil,
		HasShield: defender.EquippedShield() != nil,
		Stats:     defender.Stats(),
	}
	for _, h := range hooks.Of[hooks.ModifyAC](defender.Hooks()) {
		if err := h.ModifyAC(&hactx); err != nil {
			ctx.Sink.Emit(trace.ErrorEvent("ModifyAC hook failed", err))
			return Result{}, err
		}
	}
	if err := modifier(rollCtx); err != nil {
		return Result{}, err
	}
	rollCtx.DC = rules.AC(defender, rules.ArmorClassCtx(hactx))
	rollCtx.RollD20()
	// Success is the hit: a natural 20 hits and a natural 1 misses.
	rollCtx.Success = rollCtx.Natural20 || (!rollCtx.Natural1 && rollCtx.Success)

	outcome := rollCtx.Snapshot()
	tags := maps.Clone(actx.Tags)
	maps.Copy(tags, dmg.Tags)
	dmg.Tags = tags
	return Result{
		Events: []events.Event{
			events.Targeted{SourceActorID: attacker.ID(), TargetActorID: defender.ID()},
			events.Attack{OperationID: ctx.OperationID, AttackerID: attacker.ID(), DefenderID: defender.ID(), Cost: cost, Roll: outcome},
		},
		Next: []intent.Intent{intent.IntentAttackRoll{AttackerID: attacker.ID(), DefenderID: defender.ID(), Roll: outcome, Damage: dmg}},
	}, nil
}

// spend is a TurnBudgetSpent for each of cost, in order.
func spend(actorID types.ActorID, cost types.ActionCost, action types.ActionType) []events.Event {
	evts := []events.Event{events.TurnBudgetSpent{
		ActorID: actorID,
		Cost:    cost,
		Action:  action,
	}}
	return evts
}

// useFeature is the ActivateFeature event that spends one use of f, a feature
// of actorID. The reducer calls f's Use.
func useFeature(actorID types.ActorID, f hooks.Feature) events.ActivateFeature {
	ev := events.ActivateFeature{TargetID: actorID, InstanceID: f.ID()}
	if feat, ok := f.(feature.Feature); ok {
		ev.Key = feat.Type()
	}
	return ev
}

// rollDice rolls d into dctx's damage, recording each die and roll.
func rollDice(dctx *hooks.DamageCtx, d dice.Dice) {
	for _, die := range d {
		dctx.Dice = append(dctx.Dice, die)
		r := die.Roll(dctx.Rng)
		dctx.Rolls = append(dctx.Rolls, r)
		dctx.Damage += r
	}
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
