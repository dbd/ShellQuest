package resolve

import (
	"slices"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

const (
	testSpellAttack        types.SpellKey = "test.spell.attack"
	testSpellDirect        types.SpellKey = "test.spell.direct"
	testSpellEffect        types.SpellKey = "test.spell.effect"
	testSpellCantripScaled types.SpellKey = "test.spell.cantrip.scaled"
	testSpellLevelScaled   types.SpellKey = "test.spell.level.scaled"
	testSpellSave          types.SpellKey = "test.spell.save"
	testSpellSaveZero      types.SpellKey = "test.spell.save.zero"
	testSpellSaveAOE       types.SpellKey = "test.spell.save.aoe"
	testSpellPushHalf      types.SpellKey = "test.spell.push.half"
)

func init() {
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:        testSpellAttack,
		AttackRoll: true,
		DamageDice: dice.Dice{dice.D10},
		DamageType: types.DamageFire,
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:          testSpellDirect,
		DirectDamage: true,
		DamageDice:   dice.Dice{dice.D4},
		DamageType:   types.DamageForce,
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:    testSpellEffect,
		Effect: types.EffectType("test.effect"),
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:        testSpellCantripScaled,
		AttackRoll: true,
		DamageDice: dice.Dice{dice.D10},
		DamageType: types.DamageFire,
		Scaling: types.Scaling{
			ByCasterLevel:      true,
			DicePerCasterLevel: [21]dice.Dice{5: {dice.D6}},
		},
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:        testSpellLevelScaled,
		AttackRoll: true,
		DamageDice: dice.Dice{dice.D8},
		DamageType: types.DamageFire,
		Scaling: types.Scaling{
			BySpellLevel:      true,
			DicePerSpellLevel: [10]dice.Dice{2: {dice.D6}},
		},
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:          testSpellSave,
		DirectDamage: true,
		DamageDice:   dice.Dice{dice.D4},
		DamageType:   types.DamageForce,
		SavingThrow:  &types.SavingThrow{Stat: types.Dexterity, HalfDamage: true},
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:          testSpellSaveZero,
		DirectDamage: true,
		DamageDice:   dice.Dice{dice.D4},
		DamageType:   types.DamageForce,
		SavingThrow:  &types.SavingThrow{Stat: types.Dexterity, HalfDamage: false},
	})
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:          testSpellSaveAOE,
		DirectDamage: true,
		DamageDice:   dice.Dice{dice.D4},
		DamageType:   types.DamageForce,
		SavingThrow:  &types.SavingThrow{Stat: types.Dexterity, HalfDamage: true},
		TargetingSpec: targeting.TargetSpec{
			Mode: targeting.TargetArea,
			AreaSpec: types.AreaSpec{
				Shape:  types.AreaSphere,
				Radius: 2,
			},
		},
	})
	// push.half: no real spell has HalfMove=true; single-target CON save push
	registry.GlobalRegistry.Spells.MustRegister(spell.SpellSpec{
		Key:           testSpellPushHalf,
		DirectDamage:  true,
		DamageDice:    dice.Dice{dice.D4},
		DamageType:    types.DamageThunder,
		SavingThrow:   &types.SavingThrow{Stat: types.Constitution, HalfDamage: false, HalfMove: true},
		Move:          &spell.SpellMove{Direction: types.MoveAway, Distance: 2},
		TargetingSpec: targeting.TargetSpec{LOEExempt: true},
	})
}

// wizard is a Wizard of the given level with INT 16 who knows and has prepared
// spells, with two level 1 slots. At level 1 the proficiency bonus is +2, so
// the spell save DC is 8 + 2 + 3 = 13.
func wizard(level int, spells ...types.SpellKey) *dummies.ActorBuilder {
	return dummies.Actor().
		HP(20).
		Stats(types.Stats{Str: 10, Dex: 10, Con: 10, Int: 16, Wis: 10, Cha: 10}).
		Class(types.ClassWizard, level).
		KnownSpells(types.ClassWizard, spells...).
		PreparedSpells(types.ClassWizard, spells...).
		SpellSlots([10]int{1: 2})
}

// castStateAt places the caster and one default target (all stats 10) per
// position in a state built on w (nil for the default world).
func castStateAt(t *testing.T, w *world.World, rng RNG, caster *dummies.ActorBuilder, casterPos types.Pos, targetPos ...types.Pos) (*state.State, Ctx, *state.Actor, []*state.Actor) {
	t.Helper()
	fac, s := newTestStateIn(t, w)
	c := addActor(t, fac, s, caster, casterPos)
	var targets []*state.Actor
	for _, p := range targetPos {
		targets = append(targets, addActor(t, fac, s, dummies.Actor().HP(20), p))
	}
	return s, stateCtx(s, rng), c, targets
}

// castState places the caster at (1,1) and n targets at (2,1), (3,1), ...
func castState(t *testing.T, rng RNG, caster *dummies.ActorBuilder, n int) (*state.State, Ctx, *state.Actor, []*state.Actor) {
	t.Helper()
	var pos []types.Pos
	for i := range n {
		pos = append(pos, types.Pos{X: 2 + i, Y: 1})
	}
	return castStateAt(t, nil, rng, caster, types.Pos{X: 1, Y: 1}, pos...)
}

func castIntent(caster, target *state.Actor, spellKey types.SpellKey, slotLevel int) intent.IntentCast {
	return intent.IntentCast{
		CasterID:  caster.ID(),
		TargetIDs: []types.ActorID{target.ID()},
		SpellKey:  spellKey,
		ClassKey:  types.ClassWizard,
		SlotLevel: slotLevel,
		Cost:      []types.ActionCost{types.CostAction},
	}
}

func multiCastIntent(caster *state.Actor, targets []*state.Actor, spellKey types.SpellKey, slotLevel int) intent.IntentCast {
	i := intent.IntentCast{
		CasterID:  caster.ID(),
		SpellKey:  spellKey,
		ClassKey:  types.ClassWizard,
		SlotLevel: slotLevel,
		Cost:      []types.ActionCost{types.CostAction},
	}
	for _, tg := range targets {
		i.TargetIDs = append(i.TargetIDs, tg.ID())
	}
	return i
}

func dealtDamage(evts []events.Event) (events.DealDamage, bool) {
	var dmg events.DealDamage
	var found bool
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg, found = d, true
		}
	}
	return dmg, found
}

func pushEvent(t *testing.T, evts []events.Event) events.Push {
	t.Helper()
	for _, e := range evts {
		if p, ok := e.(events.Push); ok {
			return p
		}
	}
	t.Fatal("expected events.Push")
	return events.Push{}
}

// TestResolveCastIntent_AttackSpell_SchedulesSpellAttack: an attack-roll spell
// spends the cast and schedules the spell attack; it rolls nothing itself.
func TestResolveCastIntent_AttackSpell_SchedulesSpellAttack(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, types.SpellFireBolt), 1)

	res, err := ResolveCastIntent(ctx, castIntent(caster, targets[0], types.SpellFireBolt, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertEventOrder(t, res.Events,
		events.TurnBudgetSpent{},
		events.SpellCast{},
		events.SpellSlotUsed{},
	)
	want := intent.IntentSpellAttack{CasterID: caster.ID(), TargetID: targets[0].ID(), SpellKey: types.SpellFireBolt, ClassKey: types.ClassWizard}
	if len(res.Next) != 1 || res.Next[0] != want {
		t.Errorf("want only %+v in Next, got %+v", want, res.Next)
	}
}

// TestResolveCastIntent_AttackHit verifies a hit targets, attacks, then deals damage.
func TestResolveCastIntent_AttackHit(t *testing.T) {
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, types.SpellFireBolt), 1)

	evts := route(t, s, ctx, castIntent(caster, targets[0], types.SpellFireBolt, 0))

	targeted, attack, dealt := indexOfType[events.Targeted](evts), indexOfType[events.Attack](evts), indexOfType[events.DealDamage](evts)
	if targeted < 0 || attack < targeted || dealt < attack {
		t.Errorf("want Targeted, Attack, then DealDamage, got %v", evts)
	}
}

// TestResolveCastIntent_AttackMiss verifies a miss emits Attack but no DealDamage.
func TestResolveCastIntent_AttackMiss(t *testing.T) {
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 1}, wizard(1, types.SpellFireBolt), 1)

	evts := route(t, s, ctx, castIntent(caster, targets[0], types.SpellFireBolt, 0))

	if indexOfType[events.Attack](evts) < 0 {
		t.Errorf("want an Attack, got %v", evts)
	}
	if _, ok := dealtDamage(evts); ok {
		t.Error("expected no DealDamage on miss")
	}
}

// TestResolveSpellAttackIntent_NoDamageBeforeWindow: the spell attack rolls
// only the d20; its damage dice are rolled by the attack-roll stage.
func TestResolveSpellAttackIntent_NoDamageBeforeWindow(t *testing.T) {
	rng := &countRNG{val: 20}
	_, ctx, caster, targets := castState(t, rng, wizard(1, types.SpellFireBolt), 1)

	res, err := ResolveSpellAttackIntent(ctx, intent.IntentSpellAttack{CasterID: caster.ID(), TargetID: targets[0].ID(), SpellKey: types.SpellFireBolt, ClassKey: types.ClassWizard})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := dealtDamage(res.Events); ok || rng.n != 1 {
		t.Errorf("want only the d20 rolled, got %d rolls and %v", rng.n, res.Events)
	}
	roll, ok := res.Next[0].(intent.IntentAttackRoll)
	if !ok || len(roll.Damage.Dice) != 1 || roll.Damage.Type != types.DamageFire || !roll.Damage.Tags.Has(types.AttackSpell) {
		t.Errorf("want the roll stage with Fire Bolt's d10 of fire, got %+v", res.Next)
	}
}

// TestResolveSpellAttackIntent_DeadCasterOrTarget: a beam whose caster or
// target is dead by the time it is rolled does nothing.
func TestResolveSpellAttackIntent_DeadCasterOrTarget(t *testing.T) {
	for _, killCaster := range []bool{true, false} {
		s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, types.SpellFireBolt), 1)
		dead := targets[0]
		if killCaster {
			dead = caster
		}
		applyEvents(s, []events.Event{events.DealDamage{DefenderID: dead.ID(), Amount: 100}})

		res, err := ResolveSpellAttackIntent(ctx, intent.IntentSpellAttack{CasterID: caster.ID(), TargetID: targets[0].ID(), SpellKey: types.SpellFireBolt, ClassKey: types.ClassWizard})
		if err != nil || len(res.Events) != 0 || len(res.Next) != 0 {
			t.Errorf("killCaster=%v: want an empty result, got %+v, %v", killCaster, res, err)
		}
	}
}

// TestResolveCastIntent_CostMustMatchCastingTime: a cast whose cost isn't the
// spell's casting time is refused, including the casting time with something
// else added. A cast with no cost has been paid for; see NoCost.
func TestResolveCastIntent_CostMustMatchCastingTime(t *testing.T) {
	for _, cost := range [][]types.ActionCost{
		{types.CostBonusAction},
		{types.CostReaction},
		{types.CostFree},
		{types.CostAction, types.CostAttack},
	} {
		_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, types.SpellFireBolt), 1)
		i := castIntent(caster, targets[0], types.SpellFireBolt, 0)
		i.Cost = cost
		if _, err := ResolveCastIntent(ctx, i); err == nil {
			t.Errorf("cost %v: want the cast refused", cost)
		}
	}
}

func indexOfType[T events.Event](evts []events.Event) int {
	for i, e := range evts {
		if _, ok := e.(T); ok {
			return i
		}
	}
	return -1
}

// TestResolveCastIntent_SlotConsumed verifies SpellSlotUsed carries the slot
// level and that applying it spends the slot.
func TestResolveCastIntent_SlotConsumed(t *testing.T) {
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellAttack), 1)

	evts := route(t, s, ctx, castIntent(caster, targets[0], testSpellAttack, 1))

	var found bool
	for _, e := range evts {
		if su, ok := e.(events.SpellSlotUsed); ok {
			found = true
			if su.SlotLevel != 1 {
				t.Errorf("SpellSlotUsed.SlotLevel: want 1, got %d", su.SlotLevel)
			}
		}
	}
	if !found {
		t.Error("expected SpellSlotUsed event")
	}
	if got := caster.SpellSlotsRemaining()[1]; got != 1 {
		t.Errorf("level 1 slots after cast: want 1, got %d", got)
	}
}

// TestResolveCastIntent_NoSlotAvailable verifies error when the actor has no slot at the requested level.
func TestResolveCastIntent_NoSlotAvailable(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20},
		wizard(1, testSpellAttack).SpellSlots([10]int{}), 1)

	_, err := ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellAttack, 1))
	if err == nil {
		t.Fatal("expected error for no spell slots, got nil")
	}
}

// TestResolveCastIntent_SpellNotKnown verifies error when the caster doesn't know the spell.
func TestResolveCastIntent_SpellNotKnown(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellDirect), 1)

	_, err := ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellAttack, 1))
	if err == nil {
		t.Fatal("expected error for unknown spell, got nil")
	}
}

// TestResolveCastIntent_WrongClassKey verifies error when the spell is known but not via the given class.
func TestResolveCastIntent_WrongClassKey(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellAttack), 1)

	i := castIntent(caster, targets[0], testSpellAttack, 1)
	i.ClassKey = types.ClassBarbarian
	_, err := ResolveCastIntent(ctx, i)
	if err == nil {
		t.Fatal("expected error for wrong class key, got nil")
	}
}

// TestResolveCastIntent_OutOfActions verifies error when the caster has no action available.
func TestResolveCastIntent_OutOfActions(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20},
		wizard(1, testSpellAttack).Budget(types.TurnBudget{ActionsUsed: 1}), 1)

	_, err := ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellAttack, 1))
	if err == nil {
		t.Fatal("expected error for no actions, got nil")
	}
}

// TestResolveCastIntent_MultiTarget verifies each target gets independent Targeted/Attack/DealDamage events.
func TestResolveCastIntent_MultiTarget(t *testing.T) {
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellAttack), 2)

	evts := route(t, s, ctx, multiCastIntent(caster, targets, testSpellAttack, 1))

	var targeted, attacks, damage int
	for _, e := range evts {
		switch e.(type) {
		case events.Targeted:
			targeted++
		case events.Attack:
			attacks++
		case events.DealDamage:
			damage++
		}
	}

	if targeted != 2 {
		t.Errorf("want 2 Targeted events, got %d", targeted)
	}
	if attacks != 2 {
		t.Errorf("want 2 Attack events, got %d", attacks)
	}
	if damage != 2 {
		t.Errorf("want 2 DealDamage events, got %d", damage)
	}
}

// TestResolveCastIntent_BeamsResolveInTurn: each beam resolves fully, its
// window and damage included, before the next beam is rolled.
func TestResolveCastIntent_BeamsResolveInTurn(t *testing.T) {
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellAttack), 2)
	var windows []events.Event
	w := func(ev events.Event) []intent.Intent {
		if _, ok := ev.(events.Attack); ok {
			windows = append(windows, ev)
		}
		return nil
	}

	evts, err := drive(s, ctx, multiCastIntent(caster, targets, testSpellAttack, 1), w)
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if len(windows) != 2 {
		t.Fatalf("want a window per beam, got %v", windows)
	}
	var order []types.ActorID
	for _, e := range evts {
		switch e := e.(type) {
		case events.Attack:
			order = append(order, e.DefenderID)
		case events.DealDamage:
			order = append(order, -e.DefenderID)
		}
	}
	a, b := targets[0].ID(), targets[1].ID()
	if want := []types.ActorID{a, -a, b, -b}; !slices.Equal(order, want) {
		t.Errorf("want beam 1's attack and damage before beam 2's, got %v (negative is damage)", order)
	}
}

// TestResolveCastIntent_CasterKilledMidCast_NoLaterBeams: a caster dropped by
// a reaction to the first beam fires no later beams; the first beam stands.
func TestResolveCastIntent_CasterKilledMidCast_NoLaterBeams(t *testing.T) {
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellAttack).HP(1), 2)
	w := func(ev events.Event) []intent.Intent {
		if d, ok := ev.(events.DealDamage); ok && d.DefenderID == targets[0].ID() {
			return []intent.Intent{intent.IntentAttack{AttackerID: targets[0].ID(), DefenderID: caster.ID()}}
		}
		return nil
	}

	evts, err := drive(s, ctx, multiCastIntent(caster, targets, testSpellAttack, 1), w)
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if !caster.IsDead() {
		t.Fatal("setup: want the caster killed by the reaction")
	}
	var hitFirst bool
	for _, e := range evts {
		if a, ok := e.(events.Attack); ok && a.DefenderID == targets[1].ID() {
			t.Errorf("want no beam at the second target, got %v", evts)
		}
		if d, ok := e.(events.DealDamage); ok && d.DefenderID == targets[0].ID() {
			hitFirst = true
		}
	}
	if !hitFirst {
		t.Errorf("want the first beam's damage to stand, got %v", evts)
	}
}

// TestResolveCastIntent_DirectDamage verifies auto-hit: no Attack event, DealDamage emitted.
func TestResolveCastIntent_DirectDamage(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 4}, wizard(1, testSpellDirect), 1)

	evts, err := eventsOf(ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellDirect, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		if _, ok := e.(events.Attack); ok {
			t.Error("expected no Attack event for DirectDamage spell")
		}
	}
	if _, ok := dealtDamage(evts); !ok {
		t.Error("expected DealDamage event for DirectDamage spell")
	}
}

// TestResolveCastIntent_CantripScaling verifies ByCasterLevel adds dice at the right caster level.
func TestResolveCastIntent_CantripScaling(t *testing.T) {
	// Fire Bolt at level 5: DicePerCasterLevel[5] = {D10}.
	// FixedRNGVal{20}: natural 20 hits, base D10 = 20, scaling D10 = 20 → total 40.
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(5, types.SpellFireBolt), 1)

	evts := route(t, s, ctx, castIntent(caster, targets[0], types.SpellFireBolt, 0))

	// base D10(20) + cantrip D10(20) = 40; without scaling it would be 20
	if dmg, _ := dealtDamage(evts); dmg.Amount != 40 {
		t.Errorf("CantripScaling: want damage 40, got %d", dmg.Amount)
	}
}

// TestResolveCastIntent_SpellLevelScaling verifies BySpellLevel adds dice when upcast.
func TestResolveCastIntent_SpellLevelScaling(t *testing.T) {
	// SlotLevel 2: base D8(20) + DicePerSpellLevel[2]={D6}(20) = 40; without scaling it would be 20.
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20},
		wizard(3, testSpellLevelScaled).SpellSlots([10]int{1: 4, 2: 2}), 1)

	evts := route(t, s, ctx, castIntent(caster, targets[0], testSpellLevelScaled, 2))

	// base D8(20) + level-2 D6(20) = 40
	if dmg, _ := dealtDamage(evts); dmg.Amount != 40 {
		t.Errorf("SpellLevelScaling: want damage 40, got %d", dmg.Amount)
	}
}

// TestResolveCastIntent_AppliesEffect: a spell with Effect set applies it to
// each target, after the base events, and deals no damage.
func TestResolveCastIntent_AppliesEffect(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 10}, wizard(1, testSpellEffect), 1)

	evts, err := eventsOf(ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellEffect, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		switch e.(type) {
		case events.Attack, events.DealDamage:
			t.Errorf("unexpected event %T for an effect spell", e)
		}
	}

	assertEventOrder(t, evts,
		events.TurnBudgetSpent{},
		events.SpellCast{},
		events.SpellSlotUsed{},
		events.Targeted{},
		events.ApplyEffect{},
	)
	eff := evts[indexOfType[events.ApplyEffect](evts)].(events.ApplyEffect)
	if eff.TargetID != targets[0].ID() || eff.SourceActorID != caster.ID() || eff.EffectType != "test.effect" {
		t.Errorf("want test.effect on the target from the caster, got %+v", eff)
	}
}

// TestResolveCastIntent_NoCost: a cast with no cost has been paid for by
// whatever scheduled it. It spends no action but still spends the slot.
func TestResolveCastIntent_NoCost(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 10}, wizard(1, testSpellEffect), 1)
	i := castIntent(caster, targets[0], testSpellEffect, 1)
	i.Cost = nil

	evts, err := eventsOf(ResolveCastIntent(ctx, i))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if indexOfType[events.TurnBudgetSpent](evts) >= 0 {
		t.Errorf("want nothing spent from the budget, got %v", evts)
	}
	if indexOfType[events.SpellSlotUsed](evts) < 0 {
		t.Errorf("want the slot spent, got %v", evts)
	}
}

// assertEventOrder checks that evts contains the given event types in sequence.
func assertEventOrder(t *testing.T, evts []events.Event, expected ...events.Event) {
	t.Helper()
	if len(evts) != len(expected) {
		t.Fatalf("event count: want %d, got %d: %v", len(expected), len(evts), evts)
	}
	for i, want := range expected {
		wantType := eventTypeName(want)
		gotType := eventTypeName(evts[i])
		if wantType != gotType {
			t.Errorf("evts[%d]: want %s, got %s", i, wantType, gotType)
		}
	}
}

// TestResolveCastIntent_SaveFail verifies a failed save emits full damage and
// that applying it lowers the target's HP.
func TestResolveCastIntent_SaveFail(t *testing.T) {
	// Val=1: D20=1 < DC 13 → failed; D4=1 → 1 damage.
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 1}, wizard(1, testSpellSave), 1)

	evts := route(t, s, ctx, castIntent(caster, targets[0], testSpellSave, 1))

	assertEventOrder(t, evts,
		events.TurnBudgetSpent{},
		events.SpellCast{},
		events.SpellSlotUsed{},
		events.Targeted{},
		events.SavingThrow{},
		events.DealDamage{},
	)
	if got := targets[0].HP(); got != 19 {
		t.Errorf("target HP: want 19, got %d", got)
	}
}

// TestResolveCastIntent_SaveSuccess_Half verifies a successful save with HalfDamage emits half damage.
func TestResolveCastIntent_SaveSuccess_Half(t *testing.T) {
	// Val=20: D20=20 ≥ DC 13 → saved; D4=20 → base=20, halved=10
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellSave), 1)

	evts, err := eventsOf(ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellSave, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEventOrder(t, evts,
		events.TurnBudgetSpent{},
		events.SpellCast{},
		events.SpellSlotUsed{},
		events.Targeted{},
		events.SavingThrow{},
		events.DealDamage{},
	)

	if dmg, _ := dealtDamage(evts); dmg.Amount != 10 {
		t.Errorf("SaveSuccess_Half: want damage 10, got %d", dmg.Amount)
	}
}

// TestResolveCastIntent_SaveSuccess_Zero verifies a successful save with HalfDamage=false emits no damage.
func TestResolveCastIntent_SaveSuccess_Zero(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellSaveZero), 1)

	evts, err := eventsOf(ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellSaveZero, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, ok := dealtDamage(evts); ok {
		t.Error("expected no DealDamage on save with HalfDamage=false")
	}
}

// TestResolveCastIntent_SavingThrowEvent verifies SavingThrow event fields.
// DC = 8 + 2 (level 1 prof) + 3 (Int:16 mod) = 13; target Dex:10 → bonus 0; Val=1 → total=1, fail.
func TestResolveCastIntent_SavingThrowEvent(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 1}, wizard(1, testSpellSave), 1)

	evts, err := eventsOf(ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellSave, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var st events.SavingThrow
	var found bool
	for _, e := range evts {
		if s, ok := e.(events.SavingThrow); ok {
			st = s
			found = true
		}
	}
	if !found {
		t.Fatal("expected SavingThrow event")
	}
	if st.ActorID != targets[0].ID() {
		t.Errorf("SavingThrow.ActorID: want %d, got %d", targets[0].ID(), st.ActorID)
	}
	if st.Stat != types.Dexterity {
		t.Errorf("SavingThrow.Stat: want Dexterity, got %v", st.Stat)
	}
	if st.DC != 13 {
		t.Errorf("SavingThrow.DC: want 13, got %d", st.DC)
	}
	if st.Roll != 1 {
		t.Errorf("SavingThrow.Roll: want 1, got %d", st.Roll)
	}
	if st.Total != 1 {
		t.Errorf("SavingThrow.Total: want 1, got %d", st.Total)
	}
	if st.Success {
		t.Error("SavingThrow.Success: want false, got true")
	}
}

// TestResolveCastIntent_AOESave verifies AOE: both actors in the area get SavingThrow and DealDamage.
func TestResolveCastIntent_AOESave(t *testing.T) {
	_, ctx, caster, _ := castStateAt(t, world.New(10, 10), testutil.FixedRNGVal{Val: 1},
		wizard(1, testSpellSaveAOE), types.Pos{X: 0, Y: 0},
		types.Pos{X: 5, Y: 5}, types.Pos{X: 5, Y: 6})

	evts, err := eventsOf(ResolveCastIntent(ctx, intent.IntentCast{
		CasterID:  caster.ID(),
		SpellKey:  testSpellSaveAOE,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
		Pos:       types.Pos{X: 5, Y: 5},
		Cost:      []types.ActionCost{types.CostAction},
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var saves, damage int
	for _, e := range evts {
		switch e.(type) {
		case events.SavingThrow:
			saves++
		case events.DealDamage:
			damage++
		}
	}
	if saves != 2 {
		t.Errorf("AOESave: want 2 SavingThrow events, got %d", saves)
	}
	if damage != 2 {
		t.Errorf("AOESave: want 2 DealDamage events, got %d", damage)
	}
}

func fireBoltDamage(t *testing.T, level int) int {
	t.Helper()
	s, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(level, types.SpellFireBolt), 1)
	evts := route(t, s, ctx, castIntent(caster, targets[0], types.SpellFireBolt, 0))
	dmg, _ := dealtDamage(evts)
	return dmg.Amount
}

func TestFireBolt_Level11Scales(t *testing.T) {
	// DicePerCasterLevel[11] = {D10, D10}: base D10(20) + 2×D10(20) = 60.
	if got := fireBoltDamage(t, 11); got != 60 {
		t.Errorf("FireBolt level 11: want 60 (3d10), got %d", got)
	}
}

func TestFireBolt_Level17Scales(t *testing.T) {
	// DicePerCasterLevel[17] = {D10, D10, D10}: base D10(20) + 3×D10(20) = 80.
	if got := fireBoltDamage(t, 17); got != 80 {
		t.Errorf("FireBolt level 17: want 80 (4d10), got %d", got)
	}
}

func TestMagicMissile_AlwaysHits(t *testing.T) {
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 4}, wizard(1, types.SpellMagicMissile), 3)

	evts, err := eventsOf(ResolveCastIntent(ctx, multiCastIntent(caster, targets, types.SpellMagicMissile, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var damage int
	for _, e := range evts {
		switch e.(type) {
		case events.Attack:
			t.Error("Magic Missile must not emit Attack event")
		case events.DealDamage:
			damage++
		}
	}
	if damage != 3 {
		t.Errorf("want 3 DealDamage events (3 darts), got %d", damage)
	}
}

func TestMagicMissile_DartDamage(t *testing.T) {
	// FixedRNG{4}: D4 = 4, +1 = 5 force per dart.
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 4}, wizard(1, types.SpellMagicMissile), 3)

	evts, err := eventsOf(ResolveCastIntent(ctx, multiCastIntent(caster, targets, types.SpellMagicMissile, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, e := range evts {
		d, ok := e.(events.DealDamage)
		if !ok {
			continue
		}
		if d.Amount != 5 {
			t.Errorf("dart damage: want 5 (1d4+1 with roll 4), got %d", d.Amount)
		}
		if d.DamageType != types.DamageForce {
			t.Errorf("dart type: want Force, got %v", d.DamageType)
		}
	}
}

func TestMagicMissile_UpcastLevel2(t *testing.T) {
	// Level 2 slot: TargetPerLevel[2] = 4 darts.
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 4},
		wizard(3, types.SpellMagicMissile).SpellSlots([10]int{1: 4, 2: 2}), 4)

	evts, err := eventsOf(ResolveCastIntent(ctx, multiCastIntent(caster, targets, types.SpellMagicMissile, 2)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var damage int
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			damage++
		}
	}
	if damage != 4 {
		t.Errorf("upcast level 2: want 4 DealDamage events, got %d", damage)
	}
}

// thunderwaveState puts the caster at {5,5} and one target at tPos in a 10x10
// world. The cube AOE (CasterOrigin, Length=3) covers {4..6, 4..6}.
func thunderwaveState(t *testing.T, rng RNG, tPos types.Pos) (*state.State, Ctx, *state.Actor, *state.Actor) {
	t.Helper()
	s, ctx, caster, targets := castStateAt(t, world.New(10, 10), rng,
		wizard(1, types.SpellThunderwave), types.Pos{X: 5, Y: 5}, tPos)
	return s, ctx, caster, targets[0]
}

func thunderwaveIntent(caster *state.Actor) intent.IntentCast {
	return intent.IntentCast{
		CasterID:  caster.ID(),
		SpellKey:  types.SpellThunderwave,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
		Cost:      []types.ActionCost{types.CostAction},
	}
}

// TestResolveCastIntent_PushOnFail verifies a failed CON save pushes the target 2 tiles away.
// caster at {5,5}, target at {6,5}; push direction +X → TargetPos {8,5}.
func TestResolveCastIntent_PushOnFail(t *testing.T) {
	// Val=1: CON save total = 1 + 0 = 1 < DC 13 → fail → full push 2 tiles
	_, ctx, caster, _ := thunderwaveState(t, testutil.FixedRNGVal{Val: 1}, types.Pos{X: 6, Y: 5})

	evts, err := eventsOf(ResolveCastIntent(ctx, thunderwaveIntent(caster)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	push := pushEvent(t, evts)
	wantPos := types.Pos{X: 8, Y: 5}
	if push.TargetPos != wantPos {
		t.Errorf("PushOnFail: TargetPos want %v, got %v", wantPos, push.TargetPos)
	}
	if push.FromPos != (types.Pos{X: 6, Y: 5}) {
		t.Errorf("PushOnFail: FromPos want {6,5}, got %v", push.FromPos)
	}
}

// TestResolveCastIntent_NoPushOnSave verifies a successful save with HalfMove=false emits Push at FromPos.
func TestResolveCastIntent_NoPushOnSave(t *testing.T) {
	// Val=20: CON save total = 20 + 0 = 20 ≥ DC 13 → success; HalfMove=false → dist=0
	_, ctx, caster, _ := thunderwaveState(t, testutil.FixedRNGVal{Val: 20}, types.Pos{X: 6, Y: 5})

	evts, err := eventsOf(ResolveCastIntent(ctx, thunderwaveIntent(caster)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fromPos := types.Pos{X: 6, Y: 5}
	if push := pushEvent(t, evts); push.TargetPos != fromPos {
		t.Errorf("NoPushOnSave: TargetPos want %v (no movement), got %v", fromPos, push.TargetPos)
	}
}

// TestResolveCastIntent_PushHalfOnSave verifies a successful save with HalfMove=true pushes 1 tile.
func TestResolveCastIntent_PushHalfOnSave(t *testing.T) {
	// Val=20: CON save succeeds; HalfMove=true → dist=2/2=1
	_, ctx, caster, targets := castState(t, testutil.FixedRNGVal{Val: 20}, wizard(1, testSpellPushHalf), 1)

	evts, err := eventsOf(ResolveCastIntent(ctx, castIntent(caster, targets[0], testSpellPushHalf, 1)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// target at {2,1}, push direction +X, 1 tile → {3,1}
	wantPos := types.Pos{X: 3, Y: 1}
	if push := pushEvent(t, evts); push.TargetPos != wantPos {
		t.Errorf("PushHalfOnSave: TargetPos want %v, got %v", wantPos, push.TargetPos)
	}
}

// TestResolveCastIntent_PushBlockedByWall verifies a wall in the push path stops movement at FromPos.
func TestResolveCastIntent_PushBlockedByWall(t *testing.T) {
	// Val=1: save fails → full dist=2, but wall immediately in the push path stops it
	_, ctx, caster, _ := thunderwaveState(t, testutil.FixedRNGVal{Val: 1}, types.Pos{X: 6, Y: 5})
	ctx.World.SetWall(types.Pos{X: 7, Y: 5})

	evts, err := eventsOf(ResolveCastIntent(ctx, thunderwaveIntent(caster)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fromPos := types.Pos{X: 6, Y: 5}
	if push := pushEvent(t, evts); push.TargetPos != fromPos {
		t.Errorf("PushBlockedByWall: TargetPos want %v (blocked), got %v", fromPos, push.TargetPos)
	}
}

// TestResolveCastIntent_ExcludesCaster verifies ExcludeCaster=true skips the caster in the AOE target list.
// Thunderwave: cube CasterOrigin Length=3 → half=1 → area {4..6, 4..6}; caster {5,5} and target {5,6} both inside.
func TestResolveCastIntent_ExcludesCaster(t *testing.T) {
	_, ctx, caster, _ := thunderwaveState(t, testutil.FixedRNGVal{Val: 1}, types.Pos{X: 5, Y: 6})

	evts, err := eventsOf(ResolveCastIntent(ctx, thunderwaveIntent(caster)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var targeted int
	for _, e := range evts {
		if ev, ok := e.(events.Targeted); ok {
			targeted++
			if ev.TargetActorID == caster.ID() {
				t.Error("ExcludesCaster: caster must not be targeted")
			}
		}
	}
	if targeted != 1 {
		t.Errorf("ExcludesCaster: want 1 Targeted event, got %d", targeted)
	}
}

func eventTypeName(e events.Event) string {
	switch e.(type) {
	case events.TurnBudgetSpent:
		return "TurnBudgetSpent"
	case events.SpellCast:
		return "SpellCast"
	case events.SpellSlotUsed:
		return "SpellSlotUsed"
	case events.Targeted:
		return "Targeted"
	case events.Attack:
		return "Attack"
	case events.DealDamage:
		return "DealDamage"
	case events.SavingThrow:
		return "SavingThrow"
	case events.Push:
		return "Push"
	default:
		return "unknown"
	}
}
