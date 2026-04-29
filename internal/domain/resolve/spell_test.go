package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/trace"
)

const (
	testSpellAttack        types.SpellKey = "test.spell.attack"
	testSpellDirect        types.SpellKey = "test.spell.direct"
	testSpellEffect        types.SpellKey = "test.spell.effect"
	testSpellCantripScaled types.SpellKey = "test.spell.cantrip.scaled"
	testSpellLevelScaled   types.SpellKey = "test.spell.level.scaled"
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
			DicePerCasterLevel: [21]dice.Die{5: dice.D6},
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
}

func makeSpellCtx(rng RNG, actors map[types.ActorID]*testutil.Actor) Ctx {
	return Ctx{
		RNG:  rng,
		Sink: trace.NopSink{},
		CasterLookup: func(id types.ActorID) (Caster, bool) {
			a, ok := actors[id]
			return a, ok
		},
		ControllerLookup: func(id types.ActorID) (controller.Controller, bool) {
			return nil, false
		},
	}
}

func newSpellCaster(id types.ActorID, spellKey types.SpellKey) *testutil.Actor {
	return testutil.NewMockActor(id).
		WithStats(types.Stats{Int: 16}).
		WithProfBonus(3).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 1}).
		WithSpellClass(spellKey, types.ClassWizard).
		WithPreparedSpells(spellKey).
		WithSpellSlots([10]int{1: 2})
}

func newSpellTarget(id types.ActorID) *testutil.Actor {
	return testutil.NewMockActor(id).WithStats(types.Stats{Dex: 10})
}

func castIntent(casterID, targetID types.ActorID, spellKey types.SpellKey, slotLevel int) intent.IntentCast {
	return intent.IntentCast{
		CasterID:  casterID,
		TargetIDs: []types.ActorID{targetID},
		SpellKey:  spellKey,
		ClassKey:  types.ClassWizard,
		SlotLevel: slotLevel,
	}
}

// TestResolveCastIntent_AttackHit verifies a hit produces the full event sequence.
func TestResolveCastIntent_AttackHit(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellAttack),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellAttack, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEventOrder(t, evts,
		events.TurnBudgetSpent{},
		events.SpellCast{},
		events.SpellSlotUsed{},
		events.Targeted{},
		events.Attack{},
		events.DealDamage{},
	)
}

// TestResolveCastIntent_AttackMiss verifies a miss emits Attack but no DealDamage.
func TestResolveCastIntent_AttackMiss(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 1}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellAttack),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellAttack, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEventOrder(t, evts,
		events.TurnBudgetSpent{},
		events.SpellCast{},
		events.SpellSlotUsed{},
		events.Targeted{},
		events.Attack{},
	)

	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			t.Error("expected no DealDamage on miss")
		}
	}
}

// TestResolveCastIntent_SlotConsumed verifies SpellSlotUsed carries the correct slot level.
func TestResolveCastIntent_SlotConsumed(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellAttack),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellAttack, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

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
}

// TestResolveCastIntent_NoSlotAvailable verifies error when the actor has no slot at the requested level.
func TestResolveCastIntent_NoSlotAvailable(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	caster := newSpellCaster(casterID, testSpellAttack).
		WithSpellSlots([10]int{})

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	_, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellAttack, 1))
	if err == nil {
		t.Fatal("expected error for no spell slots, got nil")
	}
}

// TestResolveCastIntent_SpellNotKnown verifies error when the spell is not in SpellClasses.
func TestResolveCastIntent_SpellNotKnown(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 16}).
		WithProfBonus(3).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 1}).
		WithSpellClass(testSpellDirect, types.ClassWizard).
		WithPreparedSpells(testSpellDirect).
		WithSpellSlots([10]int{1: 2})

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	_, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellAttack, 1))
	if err == nil {
		t.Fatal("expected error for unknown spell, got nil")
	}
}

// TestResolveCastIntent_WrongClassKey verifies error when the spell is known but not via the given class.
func TestResolveCastIntent_WrongClassKey(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellAttack),
		targetID: newSpellTarget(targetID),
	})

	i := intent.IntentCast{
		CasterID:  casterID,
		TargetIDs: []types.ActorID{targetID},
		SpellKey:  testSpellAttack,
		ClassKey:  types.ClassBarbarian,
		SlotLevel: 1,
	}
	_, err := ResolveCastIntent(ctx, i)
	if err == nil {
		t.Fatal("expected error for wrong class key, got nil")
	}
}

// TestResolveCastIntent_OutOfActions verifies error when the caster has no action available.
func TestResolveCastIntent_OutOfActions(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	caster := newSpellCaster(casterID, testSpellAttack).
		WithTurnBudget(types.TurnBudget{ActionsUsed: 1})

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	_, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellAttack, 1))
	if err == nil {
		t.Fatal("expected error for no actions, got nil")
	}
}

// TestResolveCastIntent_MultiTarget verifies each target gets independent Targeted/Attack/DealDamage events.
func TestResolveCastIntent_MultiTarget(t *testing.T) {
	casterID := types.ActorID(1)
	target1ID := types.ActorID(2)
	target2ID := types.ActorID(3)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID:  newSpellCaster(casterID, testSpellAttack),
		target1ID: newSpellTarget(target1ID),
		target2ID: newSpellTarget(target2ID),
	})

	i := intent.IntentCast{
		CasterID:  casterID,
		TargetIDs: []types.ActorID{target1ID, target2ID},
		SpellKey:  testSpellAttack,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
	}

	evts, err := ResolveCastIntent(ctx, i)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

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

// TestResolveCastIntent_DirectDamage verifies auto-hit: no Attack event, DealDamage emitted.
func TestResolveCastIntent_DirectDamage(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 4}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellDirect),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellDirect, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		if _, ok := e.(events.Attack); ok {
			t.Error("expected no Attack event for DirectDamage spell")
		}
	}

	var found bool
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			found = true
		}
	}
	if !found {
		t.Error("expected DealDamage event for DirectDamage spell")
	}
}

// TestResolveCastIntent_CantripScaling verifies ByCasterLevel adds dice at the right caster level.
func TestResolveCastIntent_CantripScaling(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// Level 5 actor: DicePerCasterLevel[5] = D6.
	// FixedRNGVal{20}: natural 20 hits, base D10 = 20, scaling D6 = 20 → total 40.
	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 10}).
		WithProfBonus(2).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 5}).
		WithSpellClass(testSpellCantripScaled, types.ClassWizard).
		WithPreparedSpells(testSpellCantripScaled)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellCantripScaled, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var dmg events.DealDamage
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg = d
		}
	}

	// base D10(20) + cantrip D6(20) = 40; without scaling it would be 20
	if dmg.Amount != 40 {
		t.Errorf("CantripScaling: want damage 40, got %d", dmg.Amount)
	}
}

// TestResolveCastIntent_SpellLevelScaling verifies BySpellLevel adds dice when upcast.
func TestResolveCastIntent_SpellLevelScaling(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// SlotLevel 2: base D8(20) + DicePerSpellLevel[2]={D6}(20) = 40; without scaling it would be 20.
	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 10}).
		WithProfBonus(2).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 3}).
		WithSpellClass(testSpellLevelScaled, types.ClassWizard).
		WithPreparedSpells(testSpellLevelScaled).
		WithSpellSlots([10]int{1: 4, 2: 2})

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellLevelScaled, 2))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var dmg events.DealDamage
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg = d
		}
	}

	// base D8(20) + level-2 D6(20) = 40
	if dmg.Amount != 40 {
		t.Errorf("SpellLevelScaling: want damage 40, got %d", dmg.Amount)
	}
}

// TestResolveCastIntent_StubHandlers verifies a spell with only Effect set emits base events and no damage.
func TestResolveCastIntent_StubHandlers(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 16}).
		WithProfBonus(3).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 1}).
		WithSpellClass(testSpellEffect, types.ClassWizard).
		WithPreparedSpells(testSpellEffect).
		WithSpellSlots([10]int{1: 2})

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 10}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellEffect, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		switch e.(type) {
		case events.Attack, events.DealDamage:
			t.Errorf("unexpected event %T for stub handler", e)
		}
	}

	assertEventOrder(t, evts,
		events.TurnBudgetSpent{},
		events.SpellCast{},
		events.SpellSlotUsed{},
		events.Targeted{},
	)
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
	default:
		return "unknown"
	}
}
