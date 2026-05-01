package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/dice"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/specs/spell"
	"github.com/dbd/ShellQuest/internal/domain/targeting"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/trace"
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

func makeSpellCtx(rng RNG, actors map[types.ActorID]*testutil.Actor) Ctx {
	w := world.NewSimpleWorld()
	for id := range actors {
		_ = w.PlaceActor(id, types.Pos{X: int(id), Y: 1})
	}
	return Ctx{
		RNG:   rng,
		Sink:  trace.NopSink{},
		World: w,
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
		casterID: newSpellCaster(casterID, types.SpellFireBolt),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, types.SpellFireBolt, 0))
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
		casterID: newSpellCaster(casterID, types.SpellFireBolt),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, types.SpellFireBolt, 0))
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

	// Fire Bolt at level 5: DicePerCasterLevel[5] = {D10}.
	// FixedRNGVal{20}: natural 20 hits, base D10 = 20, scaling D10 = 20 → total 40.
	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 10}).
		WithProfBonus(2).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 5}).
		WithSpellClass(types.SpellFireBolt, types.ClassWizard).
		WithPreparedSpells(types.SpellFireBolt)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, types.SpellFireBolt, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var dmg events.DealDamage
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg = d
		}
	}

	// base D10(20) + cantrip D10(20) = 40; without scaling it would be 20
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

// TestResolveCastIntent_SaveFail verifies a failed save emits full damage.
func TestResolveCastIntent_SaveFail(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 1}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellSave),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellSave, 1))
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
}

// TestResolveCastIntent_SaveSuccess_Half verifies a successful save with HalfDamage emits half damage.
func TestResolveCastIntent_SaveSuccess_Half(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// Val=20: D20=20 ≥ DC14 → saved; D4=20 → base=20, halved=10
	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellSave),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellSave, 1))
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

	var dmg events.DealDamage
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg = d
		}
	}
	if dmg.Amount != 10 {
		t.Errorf("SaveSuccess_Half: want damage 10, got %d", dmg.Amount)
	}
}

// TestResolveCastIntent_SaveSuccess_Zero verifies a successful save with HalfDamage=false emits no damage.
func TestResolveCastIntent_SaveSuccess_Zero(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellSaveZero),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellSaveZero, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			t.Error("expected no DealDamage on save with HalfDamage=false")
		}
	}
}

// TestResolveCastIntent_SavingThrowEvent verifies SavingThrow event fields.
// DC = 8 + 3 (prof) + 3 (Int:16 mod) = 14; target Dex:10 → bonus 0; Val=1 → total=1, fail.
func TestResolveCastIntent_SavingThrowEvent(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 1}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellSave),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellSave, 1))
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
	if st.ActorID != targetID {
		t.Errorf("SavingThrow.ActorID: want %d, got %d", targetID, st.ActorID)
	}
	if st.Stat != types.Dexterity {
		t.Errorf("SavingThrow.Stat: want Dexterity, got %v", st.Stat)
	}
	if st.DC != 14 {
		t.Errorf("SavingThrow.DC: want 14, got %d", st.DC)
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
	casterID := types.ActorID(1)
	target1ID := types.ActorID(2)
	target2ID := types.ActorID(3)

	w := world.New(10, 10)
	_ = w.PlaceActor(target1ID, types.Pos{X: 5, Y: 5})
	_ = w.PlaceActor(target2ID, types.Pos{X: 5, Y: 6})

	actors := map[types.ActorID]*testutil.Actor{
		casterID:  newSpellCaster(casterID, testSpellSaveAOE),
		target1ID: newSpellTarget(target1ID),
		target2ID: newSpellTarget(target2ID),
	}
	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 1}, actors)
	ctx.World = w
	_ = w.PlaceActor(casterID, types.Pos{X: 0, Y: 0})

	i := intent.IntentCast{
		CasterID:  casterID,
		SpellKey:  testSpellSaveAOE,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
		Pos:       types.Pos{X: 5, Y: 5},
	}

	evts, err := ResolveCastIntent(ctx, i)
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

func TestFireBolt_Level11Scales(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// DicePerCasterLevel[11] = {D10, D10}: base D10(20) + 2×D10(20) = 60.
	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 10}).
		WithProfBonus(2).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 11}).
		WithSpellClass(types.SpellFireBolt, types.ClassWizard).
		WithPreparedSpells(types.SpellFireBolt)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, types.SpellFireBolt, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var dmg events.DealDamage
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg = d
		}
	}
	if dmg.Amount != 60 {
		t.Errorf("FireBolt level 11: want 60 (3d10), got %d", dmg.Amount)
	}
}

func TestFireBolt_Level17Scales(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// DicePerCasterLevel[17] = {D10, D10, D10}: base D10(20) + 3×D10(20) = 80.
	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 10}).
		WithProfBonus(2).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 17}).
		WithSpellClass(types.SpellFireBolt, types.ClassWizard).
		WithPreparedSpells(types.SpellFireBolt)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, types.SpellFireBolt, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var dmg events.DealDamage
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg = d
		}
	}
	if dmg.Amount != 80 {
		t.Errorf("FireBolt level 17: want 80 (4d10), got %d", dmg.Amount)
	}
}

func TestMagicMissile_AlwaysHits(t *testing.T) {
	casterID := types.ActorID(1)
	t1, t2, t3 := types.ActorID(2), types.ActorID(3), types.ActorID(4)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 4}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, types.SpellMagicMissile),
		t1:       newSpellTarget(t1),
		t2:       newSpellTarget(t2),
		t3:       newSpellTarget(t3),
	})

	i := intent.IntentCast{
		CasterID:  casterID,
		TargetIDs: []types.ActorID{t1, t2, t3},
		SpellKey:  types.SpellMagicMissile,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
	}
	evts, err := ResolveCastIntent(ctx, i)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, e := range evts {
		if _, ok := e.(events.Attack); ok {
			t.Error("Magic Missile must not emit Attack event")
		}
	}
	var damage int
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			damage++
		}
	}
	if damage != 3 {
		t.Errorf("want 3 DealDamage events (3 darts), got %d", damage)
	}
}

func TestMagicMissile_DartDamage(t *testing.T) {
	// FixedRNG{4}: D4 = 4, +1 = 5 force per dart.
	casterID := types.ActorID(1)
	t1, t2, t3 := types.ActorID(2), types.ActorID(3), types.ActorID(4)

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 4}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, types.SpellMagicMissile),
		t1:       newSpellTarget(t1),
		t2:       newSpellTarget(t2),
		t3:       newSpellTarget(t3),
	})

	i := intent.IntentCast{
		CasterID:  casterID,
		TargetIDs: []types.ActorID{t1, t2, t3},
		SpellKey:  types.SpellMagicMissile,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
	}
	evts, err := ResolveCastIntent(ctx, i)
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
	casterID := types.ActorID(1)
	t1, t2, t3, t4 := types.ActorID(2), types.ActorID(3), types.ActorID(4), types.ActorID(5)

	caster := testutil.NewMockActor(casterID).
		WithStats(types.Stats{Int: 16}).
		WithProfBonus(3).
		WithClasses(map[types.ClassKey]int{types.ClassWizard: 3}).
		WithSpellClass(types.SpellMagicMissile, types.ClassWizard).
		WithPreparedSpells(types.SpellMagicMissile).
		WithSpellSlots([10]int{1: 4, 2: 2})

	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 4}, map[types.ActorID]*testutil.Actor{
		casterID: caster,
		t1:       newSpellTarget(t1),
		t2:       newSpellTarget(t2),
		t3:       newSpellTarget(t3),
		t4:       newSpellTarget(t4),
	})

	i := intent.IntentCast{
		CasterID:  casterID,
		TargetIDs: []types.ActorID{t1, t2, t3, t4},
		SpellKey:  types.SpellMagicMissile,
		ClassKey:  types.ClassWizard,
		SlotLevel: 2,
	}
	evts, err := ResolveCastIntent(ctx, i)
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

// thunderwaveCtx builds a world with caster at {5,5} and target at tPos, and returns a Ctx using
// types.SpellThunderwave. The cube AOE (CasterOrigin, Length=3) covers {4..6, 4..6}.
func thunderwaveCtx(t *testing.T, rng testutil.FixedRNGVal, casterID, targetID types.ActorID, tPos types.Pos) Ctx {
	t.Helper()
	w := world.New(10, 10)
	_ = w.PlaceActor(casterID, types.Pos{X: 5, Y: 5})
	_ = w.PlaceActor(targetID, tPos)
	actors := map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, types.SpellThunderwave),
		targetID: newSpellTarget(targetID),
	}
	ctx := makeSpellCtx(rng, actors)
	ctx.World = w
	return ctx
}

func thunderwaveIntent(casterID types.ActorID) intent.IntentCast {
	return intent.IntentCast{
		CasterID:  casterID,
		SpellKey:  types.SpellThunderwave,
		ClassKey:  types.ClassWizard,
		SlotLevel: 1,
	}
}

// TestResolveCastIntent_PushOnFail verifies a failed CON save pushes the target 2 tiles away.
// caster at {5,5}, target at {6,5}; push direction +X → TargetPos {8,5}.
func TestResolveCastIntent_PushOnFail(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// Val=1: CON save total = 1 + (-5 mod) = -4 < DC 14 → fail → full push 2 tiles
	ctx := thunderwaveCtx(t, testutil.FixedRNGVal{Val: 1}, casterID, targetID, types.Pos{X: 6, Y: 5})

	evts, err := ResolveCastIntent(ctx, thunderwaveIntent(casterID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var push events.Push
	var found bool
	for _, e := range evts {
		if p, ok := e.(events.Push); ok {
			push = p
			found = true
		}
	}
	if !found {
		t.Fatal("expected events.Push")
	}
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
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// Val=20: CON save total = 20 + (-5) = 15 ≥ DC 14 → success; HalfMove=false → dist=0
	ctx := thunderwaveCtx(t, testutil.FixedRNGVal{Val: 20}, casterID, targetID, types.Pos{X: 6, Y: 5})

	evts, err := ResolveCastIntent(ctx, thunderwaveIntent(casterID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var push events.Push
	var found bool
	for _, e := range evts {
		if p, ok := e.(events.Push); ok {
			push = p
			found = true
		}
	}
	if !found {
		t.Fatal("expected events.Push")
	}
	fromPos := types.Pos{X: 6, Y: 5}
	if push.TargetPos != fromPos {
		t.Errorf("NoPushOnSave: TargetPos want %v (no movement), got %v", fromPos, push.TargetPos)
	}
}

// TestResolveCastIntent_PushHalfOnSave verifies a successful save with HalfMove=true pushes 1 tile.
func TestResolveCastIntent_PushHalfOnSave(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// Val=20: CON save succeeds; HalfMove=true → dist=2/2=1
	ctx := makeSpellCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		casterID: newSpellCaster(casterID, testSpellPushHalf),
		targetID: newSpellTarget(targetID),
	})

	evts, err := ResolveCastIntent(ctx, castIntent(casterID, targetID, testSpellPushHalf, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var push events.Push
	var found bool
	for _, e := range evts {
		if p, ok := e.(events.Push); ok {
			push = p
			found = true
		}
	}
	if !found {
		t.Fatal("expected events.Push")
	}
	// target at {2,1}, push direction +X, 1 tile → {3,1}
	wantPos := types.Pos{X: 3, Y: 1}
	if push.TargetPos != wantPos {
		t.Errorf("PushHalfOnSave: TargetPos want %v, got %v", wantPos, push.TargetPos)
	}
}

// TestResolveCastIntent_PushBlockedByWall verifies a wall in the push path stops movement at FromPos.
func TestResolveCastIntent_PushBlockedByWall(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	// Val=1: save fails → full dist=2, but wall immediately in the push path stops it
	ctx := thunderwaveCtx(t, testutil.FixedRNGVal{Val: 1}, casterID, targetID, types.Pos{X: 6, Y: 5})
	ctx.World.SetWall(types.Pos{X: 7, Y: 5})

	evts, err := ResolveCastIntent(ctx, thunderwaveIntent(casterID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var push events.Push
	var found bool
	for _, e := range evts {
		if p, ok := e.(events.Push); ok {
			push = p
			found = true
		}
	}
	if !found {
		t.Fatal("expected events.Push")
	}
	fromPos := types.Pos{X: 6, Y: 5}
	if push.TargetPos != fromPos {
		t.Errorf("PushBlockedByWall: TargetPos want %v (blocked), got %v", fromPos, push.TargetPos)
	}
}

// TestResolveCastIntent_ExcludesCaster verifies ExcludeCaster=true skips the caster in the AOE target list.
// Thunderwave: cube CasterOrigin Length=3 → half=1 → area {4..6, 4..6}; caster {5,5} and target {5,6} both inside.
func TestResolveCastIntent_ExcludesCaster(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)

	ctx := thunderwaveCtx(t, testutil.FixedRNGVal{Val: 1}, casterID, targetID, types.Pos{X: 5, Y: 6})

	evts, err := ResolveCastIntent(ctx, thunderwaveIntent(casterID))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var targeted int
	for _, e := range evts {
		if ev, ok := e.(events.Targeted); ok {
			targeted++
			if ev.TargetActorID == casterID {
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
