package resolve

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// ResolveCastIntent validates and resolves a cast. Any failure, including one
// on a single target, discards the whole result.
func ResolveCastIntent(ctx Ctx, i intent.IntentCast) (Result, error) {
	evts, err := resolveCast(ctx, i)
	if err != nil {
		return Result{}, err
	}
	return Result{Events: evts}, nil
}

func resolveCast(ctx Ctx, i intent.IntentCast) ([]events.Event, error) {
	var err error
	evts := []events.Event{}

	// PHASE 1: Validation

	// 1. lookup
	caster, ok := ctx.CasterLookup(i.CasterID)
	if !ok {
		return nil, fmt.Errorf("failed to lookup turn ender: %d", i.CasterID)
	}

	// 2. Log the cast inside the operation's span
	ctx.Sink.Emit(NewCastEvent(caster.ID(), i.SpellKey))

	// 3: Check cost
	spec, ok := registry.GlobalRegistry.Spells.Get(i.SpellKey)
	if !ok {
		return evts, fmt.Errorf("%s is not registered", i.SpellKey)
	}
	cost := i.Cost
	if cost <= 0 {
		// Default to action until there is evidence that there
		// are free attacks
		cost = types.CostAction
		if spec.Cost > 0 {
			cost = spec.Cost
		}
	}

	// 4: Check the economy
	switch {
	case cost == types.CostAction && !rules.HasAction(caster):
		return evts, fmt.Errorf("out of actions")
	case cost == types.CostBonusAction && !rules.HasBonusAct(caster):
		return evts, fmt.Errorf("out of bonus actions")
	case cost == types.CostReaction && !rules.HasReaction(caster):
		return evts, fmt.Errorf("out of reactions")
	}

	// 5: Block spellcasting in non-proficient armor
	if a := caster.EquippedArmor(); a != nil && !rules.IsProficientWithAny(caster, a.Tags()) {
		return evts, fmt.Errorf("cannot cast spells while wearing non-proficient armor")
	}

	// 6: Check if the spell is known by the class
	sClasses, ok := caster.SpellClass(i.SpellKey)
	if !ok || !slices.ContainsFunc(sClasses, func(c types.ClassKey) bool {
		return c == i.ClassKey
	}) {
		return evts, fmt.Errorf("%s is not known by %s", i.SpellKey, i.ClassKey)
	}

	// 7. Check if the spell is prepared
	if !slices.ContainsFunc(caster.PreparedSpells(), func(c types.SpellKey) bool {
		return c == i.SpellKey
	}) {
		return evts, fmt.Errorf("%s is not prepared", i.SpellKey)
	}

	// 7. Check if the specs exists
	class, ok := registry.GlobalRegistry.Classes.Get(i.ClassKey)
	if !ok {
		return evts, fmt.Errorf("%s is not registered", i.ClassKey)
	}

	// 8. check if we have the slot
	if i.SlotLevel > 0 && caster.SpellSlotsRemaining()[i.SlotLevel] < 1 {
		return evts, fmt.Errorf("not enough spell slots to cast %d", i.SlotLevel)
	}

	// 9. Make sure we have enough targets
	if spec.Scaling.TargetPerLevel[i.SlotLevel] > 0 && spec.Scaling.TargetPerLevel[i.SlotLevel] != len(i.TargetIDs) {
		return evts, fmt.Errorf("target count does not match spell level target count")
	}

	// 10. Make sure we have unique targets if that is required
	if spec.TargetingSpec.UniqueTargets {
		for j, tid := range i.TargetIDs {
			if slices.ContainsFunc(i.TargetIDs[j+1:], func(stid types.ActorID) bool {
				return stid == tid
			}) {
				return evts, fmt.Errorf("must contain unique target ids")
			}
		}
	}

	// PHASE 2: Base events
	evts = append(evts,
		events.TurnBudgetSpent{ActorID: i.CasterID, Cost: cost},
		events.SpellCast{ActorID: i.CasterID, SpellKey: i.SpellKey, SlotLevel: i.SlotLevel},
		events.SpellSlotUsed{ActorID: i.CasterID, SpellKey: i.SpellKey, SlotLevel: i.SlotLevel},
	)
	targets := i.TargetIDs
	cPos, ok := ctx.World.PosOf(i.CasterID)
	if !ok {
		return nil, fmt.Errorf("caster does not exist in world")
	}
	if spec.TargetingSpec.Mode == targeting.TargetArea && spec.TargetingSpec.AreaSpec.Shape != types.AreaNone {
		var er error
		targets, er = ctx.World.ActorsInArea(cPos, i.Pos, spec.TargetingSpec.AreaSpec)
		if er != nil {
			err = utils.WrapError(err, er)
			return nil, err
		}
	}

	// PHASE 3: Start actually doing stuff
	for _, targetID := range targets {
		if spec.ExcludeCaster && targetID == caster.ID() {
			continue
		}
		target, ok := ctx.CasterLookup(targetID)
		if !ok {
			// log to sink eventually
			continue
		}
		tPos, ok := ctx.World.PosOf(targetID)
		if !ok {
			return nil, fmt.Errorf("target does not exist in world")
		}
		if !spec.TargetingSpec.LOEExempt && !ctx.World.HasLineOfSight(cPos, tPos) {
			return nil, fmt.Errorf("spell must have clear path to target")
		}
		evts = append(evts,
			events.Targeted{SourceActorID: i.CasterID, TargetActorID: targetID},
		)
		var saved bool
		if spec.SavingThrow != nil {
			roll := newSavingThrowRollContext(ctx, ctx.RNG, spec.SavingThrow, caster, target)
			roll.DC = rules.SavingThrowDC(caster, class.SpellcastingProfile.Ability)
			roll.StatModifier += rules.SavingThrowBonus(target, spec.SavingThrow.Stat)
			roll.RollD20()
			saved = roll.Success
			evts = append(evts, events.SavingThrow{
				ActorID: targetID,
				Stat:    spec.SavingThrow.Stat,
				DC:      roll.DC,
				Roll:    roll.RawRoll,
				Total:   roll.Total,
				Success: roll.Success,
			})
		}
		if spec.AttackRoll {
			aEvts, er := handleSpellAttackRoll(ctx, caster, target, i, spec, class, saved)
			if er != nil {
				err = utils.WrapError(err, er)
			}
			evts = append(evts, aEvts...)
		}
		if spec.DirectDamage {
			aEvts, er := handleDirectDamage(ctx, caster, target, i, spec, class, saved)
			if er != nil {
				err = utils.WrapError(err, er)
			}
			evts = append(evts, aEvts...)
		}
		if spec.Healing {
			// stub
			_ = evts
		}
		if spec.Effect != "" {
			// stub
			_ = evts
		}
		if spec.Move != nil {
			aEvts, er := handleMove(ctx, caster, target, i, spec, saved)
			if er != nil {
				err = utils.WrapError(err, er)
			}
			evts = append(evts, aEvts...)
		}
	}

	return evts, err
}

func handleSpellAttackRoll(ctx Ctx, caster, target Caster, i intent.IntentCast, spec spell.SpellSpec, class class.ClassSpec, saved bool) ([]events.Event, error) {
	var evts []events.Event

	actx, hit, err := rollAttack(ctx, caster, target, types.RollTypeSpellAttack, &class)
	if err != nil {
		return evts, err
	}

	// 5. Attack event emitted hit or miss — opens reaction windows (e.g. Shield)
	evts = append(evts, events.Attack{AttackerID: i.CasterID, DefenderID: target.ID()})

	if !hit {
		return evts, nil
	}

	// 6. Roll spell damage
	base := spec.Scaling.BaseDmgPerLevel[i.SlotLevel]
	base += spec.BaseDamage
	for _, d := range spec.DamageDice {
		base += d.Roll(ctx.RNG)
	}
	if spec.Scaling.ByCasterLevel {
		if d := spec.Scaling.DicePerCasterLevel[caster.TotalLevel()]; len(d) != 0 {
			base += d.Roll(ctx.RNG)
		}
	}
	if spec.Scaling.BySpellLevel && i.SlotLevel > 0 {
		for _, d := range spec.Scaling.DicePerSpellLevel[i.SlotLevel] {
			base += d.Roll(ctx.RNG)
		}
	}

	// 7. Damage hooks
	dctx := hooks.NewDamageCtxFromAttack(actx, base)
	dctx.DamageType = spec.DamageType
	dctx.Tags.Add(types.AttackSpell)

	if saved {
		if spec.SavingThrow == nil || !spec.SavingThrow.HalfDamage {
			return evts, nil
		}
		dctx.BaseDamage /= 2
	}

	dmgEvents, err := rollDamage(ctx, caster, target, dctx)

	return append(evts, dmgEvents...), err
}

func handleDirectDamage(ctx Ctx, caster, target Caster, i intent.IntentCast, spec spell.SpellSpec, class class.ClassSpec, saved bool) ([]events.Event, error) {
	dctx := hooks.NewDamageCtx(caster, target, 0, ctx.RNG)
	dctx.Tags.Add(types.AttackDirectDamage)
	dctx.DamageType = spec.DamageType
	dctx.BaseDamage = spec.BaseDamage
	dctx.BaseDamage += spec.Scaling.BaseDmgPerLevel[i.SlotLevel]
	for _, die := range spec.DamageDice {
		dctx.Dice = append(dctx.Dice, die)
		roll := die.Roll(dctx.Rng)
		dctx.Rolls = append(dctx.Rolls, roll)
		dctx.Damage += roll
	}
	if spec.Scaling.ByCasterLevel {
		if d := spec.Scaling.DicePerCasterLevel[caster.TotalLevel()]; len(d) != 0 {
			for _, die := range d {
				dctx.Dice = append(dctx.Dice, die)
				roll := die.Roll(dctx.Rng)
				dctx.Rolls = append(dctx.Rolls, roll)
				dctx.Damage += roll
			}
		}
	}
	if spec.Scaling.BySpellLevel && i.SlotLevel > 0 {
		for _, die := range spec.Scaling.DicePerSpellLevel[i.SlotLevel] {
			dctx.Dice = append(dctx.Dice, die)
			roll := die.Roll(dctx.Rng)
			dctx.Rolls = append(dctx.Rolls, roll)
			dctx.Damage += roll
		}
	}

	if saved {
		if spec.SavingThrow == nil || !spec.SavingThrow.HalfDamage {
			return nil, nil
		}
		dctx.BaseDamage /= 2
		dctx.Damage /= 2
	}
	return rollDamage(ctx, caster, target, dctx)
}

func handleMove(ctx Ctx, caster, target Caster, i intent.IntentCast, spec spell.SpellSpec, saved bool) ([]events.Event, error) {
	var evts []events.Event
	dist := int(spec.Move.Distance)
	if spec.SavingThrow != nil && saved {
		if spec.SavingThrow.HalfMove {
			dist /= 2
		} else {
			dist = 0
		}
	}
	targetID := target.ID()
	if spec.TargetingSpec.Mode == targeting.TargetSelf {
		targetID = caster.ID()
	}
	cPos, ok := ctx.World.PosOf(caster.ID())
	if !ok {
		return nil, fmt.Errorf("caster does not exist in world")
	}
	fPos, ok := ctx.World.PosOf(targetID)
	if !ok {
		return nil, fmt.Errorf("target does not exist in world")
	}
	var tPos types.Pos
	switch spec.Move.Direction {
	case types.MoveTo:
		if spec.Move.Teleport {
			tPos = i.Pos
			break
		}
		tPos = i.Pos
		path := append(fPos.Path(i.Pos), i.Pos)
		for j := 0; j < len(path); j++ {
			tp := path[j]
			if !ctx.World.IsPassable(tp) {
				break
			}
			tPos = tp
		}
	case types.MoveToward:
		path := fPos.Path(cPos)
		tPos = fPos
		for j := 0; j < dist; j++ {
			tp := path[j]
			if !ctx.World.IsPassable(tp) {
				break
			}
			tPos = tp
		}
	case types.MoveAway:
		dx := fPos.X - cPos.X
		dy := fPos.Y - cPos.Y
		sx := utils.Sign(dx)
		sy := utils.Sign(dy)
		tPos = fPos
		for j := 1; j <= dist; j++ {
			tp := types.Pos{X: fPos.X + j*sx, Y: fPos.Y + j*sy}
			if !ctx.World.IsPassable(tp) {
				break
			}
			tPos = tp
		}
	}
	evts = append(evts, events.Push{TargetActorID: targetID, FromPos: fPos, TargetPos: tPos})
	return evts, nil
}
