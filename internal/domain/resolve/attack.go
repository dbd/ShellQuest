package resolve

import (
	"fmt"
	"maps"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// weaponDamage is a weapon attack's damage on a hit: the weapon's BeforeDamage
// hook adds its dice when the damage is rolled.
func weaponDamage() intent.DamageSpec {
	return intent.DamageSpec{Tags: types.Tags{types.AttackWeapon: true}}
}

// weaponAttackModifier sets a weapon attack's modifier: the weapon's ability
// and proficiency, with disadvantage in armor the attacker isn't proficient
// with.
func weaponAttackModifier(attacker Combatant) attackModifier {
	return func(r *roll.Context) error {
		w := attacker.EquippedWeapon()
		if w == nil {
			return fmt.Errorf("attacker has no weapon")
		}
		r.StatModifier = rules.AttackBonus(attacker, w.Tags(), rules.IsProficientWithAny(attacker, w.Tags()))
		if a := attacker.EquippedArmor(); a != nil && !rules.IsProficientWithAny(attacker, a.Tags()) {
			r.Disadvantage = true
		}
		return nil
	}
}

// ResolveAttackIntent checks that the attacker can pay each cost on the
// intent, spends them, and rolls the attack. The budget events come first, so
// the cost is committed before the attack's window opens. An attack with no
// cost was paid for by whatever scheduled it.
func ResolveAttackIntent(ctx Ctx, i intent.IntentAttack) (Result, error) {
	attacker, ok := ctx.CombatantLookup(i.AttackerID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup attacker: %d", i.AttackerID)
	}
	defender, ok := ctx.CombatantLookup(i.DefenderID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup defender: %d", i.DefenderID)
	}
	budget, err := payAttack(attacker, i.Cost)
	if err != nil {
		return Result{}, fmt.Errorf("cannot attack: %w", err)
	}
	ctx.Sink.Emit(NewAttackEvent(attacker.ID(), defender.ID()))
	res, err := rollAttack(ctx, attacker, defender, i.Cost, weaponDamage(), weaponAttackModifier(attacker))
	if err != nil {
		return Result{}, err
	}
	res.Events = append(budget, res.Events...)
	return res, nil
}

// payAttack is the budget event for an attack. An attack with no cost was
// already paid for, such as by a reaction, and spends nothing. Otherwise a
// feature that covers the attack for free, such as Extra Attack, pays it
// before the action does.
func payAttack(attacker Combatant, cost types.ActionCost) ([]events.Event, error) {
	if cost == 0 {
		return nil, nil
	}
	if cover, ok := rules.ActionCover(attacker, types.ActionAttack); ok {
		return []events.Event{useFeature(attacker.ID(), cover)}, nil
	}
	if err := rules.PayError(attacker, types.CostAction); err != nil {
		return nil, err
	}
	return spend(attacker.ID(), types.CostAction, types.ActionAttack), nil
}

// ResolveAttackRollIntent decides an attack after its window. It compares the
// roll against the defender's AC now, without rerolling, so a reaction that
// raised the AC turns a hit into a miss. Only a hit runs OnHit and rolls the
// damage. A defender who is gone or dead takes nothing; the attacker need only
// be present, so an attack already made lands even if its attacker has died.
func ResolveAttackRollIntent(ctx Ctx, i intent.IntentAttackRoll) (Result, error) {
	attacker, ok := ctx.CombatantLookup(i.AttackerID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup attacker: %d", i.AttackerID)
	}
	defender, ok := ctx.CombatantLookup(i.DefenderID)
	if !ok || defender.IsDead() {
		ctx.Sink.Emit(&trace.EventRaw{Name: "attack has no defender", Fields: map[string]any{"defender": i.DefenderID}})
		return Result{}, nil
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
	ac := rules.AC(defender, rules.ArmorClassCtx(hactx))
	hit := i.Roll.Natural20 || (!i.Roll.Natural1 && i.Roll.Total >= ac)
	ctx.Sink.Emit(NewAttackRollEvent(
		attacker.ID(), defender.ID(),
		i.Roll.RawRoll, i.Roll.StatModifier, ac,
		hit, i.Roll.Rerolled, i.Roll.RerolledTrigger,
	))
	if !hit {
		return Result{}, nil
	}

	actx := hooks.NewAttackCtx(attacker, defender, &roll.Context{RollOutcome: i.Roll, Rng: ctx.RNG}, ctx.RNG)
	maps.Copy(actx.Tags, i.Damage.Tags)
	if err := executeOnHit(ctx, actx, attacker, attacker.Hooks()); err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("onHit hook failed", err))
		return Result{}, err
	}
	dctx := hooks.NewDamageCtxFromAttack(actx, i.Damage.Base)
	dctx.DamageType = i.Damage.Type
	rollDice(dctx, i.Damage.Dice)
	evts, err := rollDamage(ctx, attacker, defender, dctx)
	if err != nil {
		return Result{}, err
	}
	return Result{Events: evts}, nil
}
