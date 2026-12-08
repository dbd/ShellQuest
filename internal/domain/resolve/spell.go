package resolve

import (
	"fmt"
	"slices"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/utils"
)

// ResolveCastIntent validates and resolves a cast. Any failure, including one
// on a single target, discards the whole result. An attack-roll spell spends
// the cast and schedules one IntentSpellAttack per target, in target order,
// so each is rolled after the previous target's attack has resolved.
func ResolveCastIntent(ctx Ctx, i intent.IntentCast) (Result, error) {
	var err error
	evts := []events.Event{}
	var next []intent.Intent

	// PHASE 1: Validation

	// 1. lookup
	caster, ok := ctx.CasterLookup(i.CasterID)
	if !ok {
		return Result{}, fmt.Errorf("failed to lookup caster: %d", i.CasterID)
	}

	// 2. Log the cast inside the operation's span
	ctx.Sink.Emit(NewCastEvent(caster.ID(), i.SpellKey))

	// 3: Check the cost against the casting time, then the economy
	spec, ok := registry.GlobalRegistry.Spells.Get(i.SpellKey)
	if !ok {
		return Result{}, fmt.Errorf("%s is not registered", i.SpellKey)
	}
	if err := castCost(caster, spec, i.Cost); err != nil {
		return Result{}, fmt.Errorf("cannot cast: %w", err)
	}

	// 4: Block spellcasting in non-proficient armor
	if a := caster.EquippedArmor(); a != nil && !rules.IsProficientWithAny(caster, a.Tags()) {
		return Result{}, fmt.Errorf("cannot cast spells while wearing non-proficient armor")
	}

	// 5: Check if the spell is known by the class
	sClasses, ok := caster.SpellClass(i.SpellKey)
	if !ok || !slices.ContainsFunc(sClasses, func(c types.ClassKey) bool {
		return c == i.ClassKey
	}) {
		return Result{}, fmt.Errorf("%s is not known by %s", i.SpellKey, i.ClassKey)
	}

	// 6. Check if the spell is prepared
	if !slices.ContainsFunc(caster.PreparedSpells(), func(c types.SpellKey) bool {
		return c == i.SpellKey
	}) {
		return Result{}, fmt.Errorf("%s is not prepared", i.SpellKey)
	}

	// 7. Check if the specs exists
	class, ok := registry.GlobalRegistry.Classes.Get(i.ClassKey)
	if !ok {
		return Result{}, fmt.Errorf("%s is not registered", i.ClassKey)
	}

	// 8. check if we have the slot
	if i.SlotLevel > 0 && caster.SpellSlotsRemaining()[i.SlotLevel] < 1 {
		return Result{}, fmt.Errorf("not enough spell slots to cast %d", i.SlotLevel)
	}

	// 9. Make sure we have enough targets
	if spec.Scaling.TargetPerLevel[i.SlotLevel] > 0 && spec.Scaling.TargetPerLevel[i.SlotLevel] != len(i.TargetIDs) {
		return Result{}, fmt.Errorf("target count does not match spell level target count")
	}

	// 10. Make sure we have unique targets if that is required
	if spec.TargetingSpec.UniqueTargets {
		for j, tid := range i.TargetIDs {
			if slices.ContainsFunc(i.TargetIDs[j+1:], func(stid types.ActorID) bool {
				return stid == tid
			}) {
				return Result{}, fmt.Errorf("must contain unique target ids")
			}
		}
	}

	// PHASE 2: Base events
	evts = append(evts, spend(i.CasterID, i.Cost, types.ActionCast)...)
	evts = append(evts,
		events.SpellCast{ActorID: i.CasterID, SpellKey: i.SpellKey, SlotLevel: i.SlotLevel},
		events.SpellSlotUsed{ActorID: i.CasterID, SpellKey: i.SpellKey, SlotLevel: i.SlotLevel},
	)
	targets := i.TargetIDs
	cPos, ok := ctx.Area.PosOf(i.CasterID)
	if !ok {
		return Result{}, fmt.Errorf("caster does not exist in area")
	}
	if spec.TargetingSpec.Mode == targeting.TargetAoE && spec.TargetingSpec.AoE.Shape != types.AoENone {
		var er error
		targets, er = ctx.Area.ActorsInAoE(cPos, i.Pos, spec.TargetingSpec.AoE)
		if er != nil {
			return Result{}, utils.WrapError(err, er)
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
		tPos, ok := ctx.Area.PosOf(targetID)
		if !ok {
			return Result{}, fmt.Errorf("target does not exist in area")
		}
		if !spec.TargetingSpec.LOEExempt && !ctx.Area.HasLineOfSight(cPos, tPos) {
			return Result{}, fmt.Errorf("spell must have clear path to target")
		}
		if spec.AttackRoll {
			// The spell attack stage emits Targeted with its roll.
			next = append(next, intent.IntentSpellAttack{
				CasterID:  i.CasterID,
				TargetID:  targetID,
				SpellKey:  i.SpellKey,
				ClassKey:  i.ClassKey,
				SlotLevel: i.SlotLevel,
				Cost:      i.Cost,
			})
			continue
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
		if spec.DirectDamage {
			aEvts, er := handleDirectDamage(ctx, caster, target, i, spec, saved)
			if er != nil {
				err = utils.WrapError(err, er)
			}
			evts = append(evts, aEvts...)
		}
		if spec.Healing {
			// stub
			_ = evts
		}
		if spec.Effect != "" && !saved {
			evts = append(evts, events.ApplyEffect{
				TargetID:      targetID,
				SourceActorID: caster.ID(),
				EffectType:    spec.Effect,
				Duration:      spec.Duration,
				ClassKey:      i.ClassKey,
			})
		}
		if spec.Move != nil {
			aEvts, er := handleMove(ctx, caster, target, i, spec, saved)
			if er != nil {
				err = utils.WrapError(err, er)
			}
			evts = append(evts, aEvts...)
		}
	}
	if err != nil {
		return Result{}, err
	}
	return Result{Events: evts, Next: next}, nil
}

// castCost checks that cost is the spell's casting time, then that the caster
// can pay it. A cast with no cost was paid for by whatever scheduled it, such
// as a reaction.
func castCost(caster Caster, spec spell.SpellSpec, cost types.ActionCost) error {
	want := spec.Cost
	if want < 0 {
		return fmt.Errorf("%s has an invalid cost", spec.Name)
	} else if cost == 0 {
		return nil
	}
	if cost != want {
		return fmt.Errorf("%s isn't cast that way", spec.Name)
	}
	return rules.PayError(caster, want)
}

// ResolveSpellAttackIntent rolls one spell attack: a beam or a ray. The cast
// has already paid. It stops with an empty result if the caster or target is
// gone or dead, so a caster dropped by an earlier beam's reaction fires no more
// beams.
func ResolveSpellAttackIntent(ctx Ctx, i intent.IntentSpellAttack) (Result, error) {
	caster, ok := ctx.CasterLookup(i.CasterID)
	if !ok || caster.IsDead() {
		return Result{}, nil
	}
	target, ok := ctx.CasterLookup(i.TargetID)
	if !ok || target.IsDead() {
		return Result{}, nil
	}
	spec, ok := registry.GlobalRegistry.Spells.Get(i.SpellKey)
	if !ok {
		return Result{}, fmt.Errorf("%s is not registered", i.SpellKey)
	}
	class, ok := registry.GlobalRegistry.Classes.Get(i.ClassKey)
	if !ok {
		return Result{}, fmt.Errorf("%s is not registered", i.ClassKey)
	}
	dmg := spellDamage(spec, caster, i.SlotLevel)
	dmg.Tags = types.Tags{types.AttackSpell: true}
	return rollAttack(ctx, caster, target, i.Cost, dmg, spellAttackModifier(caster, class.SpellcastingProfile.Ability))
}

// spellAttackModifier sets a spell attack's modifier: the caster's spell
// attack bonus with ability, its class's spellcasting ability.
func spellAttackModifier(caster Caster, ability types.Stat) attackModifier {
	return func(r *roll.Context) error {
		r.StatModifier = rules.SpellAttackBonus(caster, ability)
		return nil
	}
}

// spellDamage is a spell's damage at slotLevel, cast by caster, before it is
// rolled: its base and dice for the slot and caster level, and its type.
func spellDamage(spec spell.SpellSpec, caster Caster, slotLevel int) intent.DamageSpec {
	d := intent.DamageSpec{
		Base: spec.BaseDamage + spec.Scaling.BaseDmgPerLevel[slotLevel],
		Type: spec.DamageType,
	}
	d.Dice = append(d.Dice, spec.DamageDice...)
	if spec.Scaling.ByCasterLevel {
		d.Dice = append(d.Dice, spec.Scaling.DicePerCasterLevel[caster.TotalLevel()]...)
	}
	if spec.Scaling.BySpellLevel && slotLevel > 0 {
		d.Dice = append(d.Dice, spec.Scaling.DicePerSpellLevel[slotLevel]...)
	}
	return d
}

func handleDirectDamage(ctx Ctx, caster, target Caster, i intent.IntentCast, spec spell.SpellSpec, saved bool) ([]events.Event, error) {
	dmg := spellDamage(spec, caster, i.SlotLevel)
	dctx := hooks.NewDamageCtx(caster, target, dmg.Base, ctx.RNG)
	dctx.Tags.Add(types.AttackDirectDamage)
	dctx.DamageType = dmg.Type
	rollDice(dctx, dmg.Dice)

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
	cPos, ok := ctx.Area.PosOf(caster.ID())
	if !ok {
		return nil, fmt.Errorf("caster does not exist in area")
	}
	fPos, ok := ctx.Area.PosOf(targetID)
	if !ok {
		return nil, fmt.Errorf("target does not exist in area")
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
			if !ctx.Area.IsPassable(tp) {
				break
			}
			tPos = tp
		}
	case types.MoveToward:
		path := fPos.Path(cPos)
		tPos = fPos
		for j := 0; j < dist; j++ {
			tp := path[j]
			if !ctx.Area.IsPassable(tp) {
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
			if !ctx.Area.IsPassable(tp) {
				break
			}
			tPos = tp
		}
	}
	evts = append(evts, events.Push{TargetActorID: targetID, FromPos: fPos, TargetPos: tPos})
	return evts, nil
}
