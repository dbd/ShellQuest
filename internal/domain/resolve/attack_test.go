package resolve

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

// unarmedDamage is what the equipped Unarmed Strike adds to an attack's base
// damage for an attacker with STR 10: its flat 1 plus a +0 modifier.
const unarmedDamage = 1

// attackState places an attacker and a defender, both with default stats (all
// 10, so AC 10 and +0 to hit) and the default equipped Unarmed Strike. Extra
// features go on the attacker or the defender.
func attackState(t *testing.T, rng RNG, attackerFeats, defenderFeats []feature.Feature) (*state.State, Ctx, *state.Actor, *state.Actor) {
	t.Helper()
	fac, s := newTestState(t)
	ab := dummies.Actor().HP(20)
	for _, f := range attackerFeats {
		ab.Feature(f)
	}
	db := dummies.Actor().HP(20)
	for _, f := range defenderFeats {
		db.Feature(f)
	}
	attacker := addActor(t, fac, s, ab, types.Pos{X: 1, Y: 1})
	defender := addActor(t, fac, s, db, types.Pos{X: 2, Y: 1})
	return s, stateCtx(s, rng), attacker, defender
}

func stub(key types.FeatureKey) testutil.StubFeature {
	return testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: key}
}

func attackIntent(attacker, defender *state.Actor, base int) intent.IntentAttack {
	return intent.IntentAttack{
		AttackerID: attacker.ID(),
		DefenderID: defender.ID(),
		BaseDamage: base,
		DamageType: types.DamageSlashing,
	}
}

// TestResolveAttackIntent_Hit verifies that a hit produces Attack + TurnBudgetSpent events + DealDamage.
func TestResolveAttackIntent_Hit(t *testing.T) {
	// Roll 20 = natural 20, always hits.
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expect: Targeted, Attack, TurnBudgetSpent(action), TurnBudgetSpent(attack), DealDamage
	if len(evts) != 5 {
		t.Fatalf("want 5 events, got %d: %v", len(evts), evts)
	}

	if tgt, ok := evts[0].(events.Targeted); !ok {
		t.Fatalf("evts[0]: want Targeted, got %T", evts[0])
	} else if tgt.SourceActorID != attacker.ID() || tgt.TargetActorID != defender.ID() {
		t.Errorf("Targeted: want source=%d target=%d, got source=%d target=%d", attacker.ID(), defender.ID(), tgt.SourceActorID, tgt.TargetActorID)
	}
	if _, ok := evts[1].(events.Attack); !ok {
		t.Fatalf("evts[1]: want Attack, got %T", evts[1])
	}

	dmg, ok := evts[4].(events.DealDamage)
	if !ok {
		t.Fatalf("evts[4]: want DealDamage, got %T", evts[4])
	}
	if want := 5 + unarmedDamage; dmg.Amount != want {
		t.Errorf("DealDamage.Amount: want %d, got %d", want, dmg.Amount)
	}
	if dmg.DamageType != types.DamageSlashing {
		t.Errorf("DealDamage.DamageType: want DamageSlashing, got %v", dmg.DamageType)
	}
}

// TestResolveAttackIntent_Miss verifies that a miss produces Attack + budget events but no DealDamage.
func TestResolveAttackIntent_Miss(t *testing.T) {
	// Roll 1: natural 1, always misses.
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 1}, nil, nil)

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expect: Targeted, Attack, TurnBudgetSpent(action), TurnBudgetSpent(attack)
	if len(evts) != 4 {
		t.Fatalf("want 4 events, got %d: %v", len(evts), evts)
	}
	if _, ok := evts[0].(events.Targeted); !ok {
		t.Fatalf("evts[0]: want Targeted, got %T", evts[0])
	}
	if _, ok := evts[1].(events.Attack); !ok {
		t.Fatalf("evts[1]: want Attack, got %T", evts[1])
	}
	for _, e := range evts[2:] {
		if _, ok := e.(events.TurnBudgetSpent); !ok {
			t.Errorf("expected TurnBudgetSpent, got %T", e)
		}
	}
}

// TestResolveAttackIntent_Natural1_HighModifierMisses verifies a natural 1
// misses even when the total meets the defender's AC.
func TestResolveAttackIntent_Natural1_HighModifierMisses(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 1},
		[]feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.nat1.bonus"), HitBonus: 15}},
		nil)

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			t.Fatal("natural 1 dealt damage: want a miss")
		}
	}
}

// TestResolveAttackIntent_Natural20_HighACHits verifies a natural 20 hits even
// when the total is below the defender's AC.
func TestResolveAttackIntent_Natural20_HighACHits(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil,
		[]feature.Feature{&testutil.StubModifyAC{StubFeature: stub("test.attack.nat20.ac"), AC: 30}})

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var hit bool
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			hit = true
		}
	}
	if !hit {
		t.Fatal("natural 20 against AC 30 dealt no damage: want a hit")
	}
}

// TestResolveAttackIntent_HitBonusReachesRoll verifies a BeforeAttack to-hit
// bonus is part of the roll: with a +0 modifier, a 5 misses AC 10 unless the
// bonus applies.
func TestResolveAttackIntent_HitBonusReachesRoll(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 5},
		[]feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.hitbonus"), HitBonus: 5}},
		nil)

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var hit bool
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			hit = true
		}
	}
	if !hit {
		t.Fatal("roll 5 + bonus 5 against AC 10 dealt no damage: want a hit")
	}
}

// TestResolveAttackIntent_ReduceHP is the end-to-end test:
// resolve → reduce → defender HP decremented and the attacker's budget spent.
func TestResolveAttackIntent_ReduceHP(t *testing.T) {
	s, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)

	route(t, s, ctx, attackIntent(attacker, defender, 7))

	if want := 20 - 7 - unarmedDamage; defender.HP() != want {
		t.Errorf("defender HP: want %d, got %d", want, defender.HP())
	}
	if attacker.TurnBudget().AttacksUsed != 1 {
		t.Errorf("attacker AttacksUsed: want 1, got %d", attacker.TurnBudget().AttacksUsed)
	}
}

// TestResolveAttackIntent_AttackerNotFound verifies error when attacker is not in lookup.
func TestResolveAttackIntent_AttackerNotFound(t *testing.T) {
	_, s := newTestState(t)
	_, err := ResolveAttackIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentAttack{
		AttackerID: 1,
		DefenderID: 2,
	})
	if err == nil {
		t.Fatal("expected error when attacker not found")
	}
}

// TestResolveAttackIntent_DefenderNotFound verifies error when defender is not in lookup.
func TestResolveAttackIntent_DefenderNotFound(t *testing.T) {
	fac, s := newTestState(t)
	attacker := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 1, Y: 1})
	_, err := ResolveAttackIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentAttack{
		AttackerID: attacker.ID(),
		DefenderID: attacker.ID() + 1000,
	})
	if err == nil {
		t.Fatal("expected error when defender not found")
	}
}

// TestResolveAttackIntent_BeforeAttack_Error verifies executeBeforeAttack error propagates.
func TestResolveAttackIntent_BeforeAttack_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.beforeattack.err"), Err: errHook}},
		nil)

	_, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender, 0))
	wantHookErr(t, err)
}

// TestResolveAttackIntent_BeforeAttack_Cancel verifies actx.Cancel aborts the attack.
func TestResolveAttackIntent_BeforeAttack_Cancel(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.beforeattack.cancel"), Cancel: true}},
		nil)

	if _, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender, 0)); err == nil {
		t.Fatal("expected error when attack cancelled by BeforeAttack hook")
	}
}

// TestResolveAttackIntent_OnHit_Error verifies executeOnHit error propagates.
func TestResolveAttackIntent_OnHit_Error(t *testing.T) {
	// Roll 20 to guarantee a hit so OnHit fires.
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubOnHit{StubFeature: stub("test.attack.onhit.err"), Err: errHook}},
		nil)

	_, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5))
	wantHookErr(t, err)
}

// TestResolveAttackIntent_BeforeDamage_Error verifies executeBeforeDamage error propagates.
func TestResolveAttackIntent_BeforeDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubBeforeDamage{StubFeature: stub("test.attack.beforedamage.err"), Err: errHook}},
		nil)

	_, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5))
	wantHookErr(t, err)
}

// TestResolveAttackIntent_DamageCancelled verifies dctx.Cancel suppresses DealDamage.
func TestResolveAttackIntent_DamageCancelled(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubBeforeDamage{StubFeature: stub("test.attack.beforedamage.cancel"), Cancel: true}},
		nil)

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5)))
	if err == nil {
		t.Fatalf("expected error but didn't get one")
	}
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			t.Error("expected no DealDamage when damage is cancelled")
		}
	}
}

// TestResolveAttackIntent_ModifyAttackingDamage_Error verifies executeModifyDamage attacker error propagates.
func TestResolveAttackIntent_ModifyAttackingDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubModifyAttackingDamage{StubFeature: stub("test.attack.modifyattacking.err"), Err: errHook}},
		nil)

	_, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5))
	wantHookErr(t, err)
}

// TestResolveAttackIntent_ModifyIncomingDamage_Error verifies executeModifyDamage defender error propagates.
func TestResolveAttackIntent_ModifyIncomingDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		nil,
		[]feature.Feature{&testutil.StubModifyIncomingDamage{StubFeature: stub("test.attack.modifyincoming.err"), Err: errHook}})

	_, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5))
	wantHookErr(t, err)
}

// TestResolveAttackIntent_ConvertDamageType verifies dctx.ConvertTo replaces the damage type.
func TestResolveAttackIntent_ConvertDamageType(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubModifyAttackingDamage{StubFeature: stub("test.attack.convert"), ConvertTo: types.DamageFire}},
		nil)

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var dmg events.DealDamage
	for _, e := range evts {
		if d, ok := e.(events.DealDamage); ok {
			dmg = d
		}
	}
	if dmg.DamageType != types.DamageFire {
		t.Errorf("expected DamageFire after conversion, got %v", dmg.DamageType)
	}
}

// concentratingDefender places a defender with a real Concentrating feature for castID.
func concentratingDefender(t *testing.T, rng RNG, castID types.CastInstanceID) (Ctx, *state.Actor, *state.Actor) {
	t.Helper()
	fac, s := newTestState(t)
	attacker := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 1, Y: 1})
	defender := addActor(t, fac, s, dummies.Actor().HP(40).
		FeatureSpec(types.FeatureConcentrating, map[string]any{"castInstanceID": uint64(castID)}),
		types.Pos{X: 2, Y: 1})
	return stateCtx(s, rng), attacker, defender
}

// TestResolveAttackIntent_ConcentrationSave_Failed verifies a failed concentration save emits ExpireEffect.
func TestResolveAttackIntent_ConcentrationSave_Failed(t *testing.T) {
	castID := types.NewCastInstanceID()
	// SeqRNG: roll 20 (attack hits), then roll 1 (concentration check fails, DC=10 for 21 damage).
	ctx, attacker, defender := concentratingDefender(t, &testutil.SeqRNG{Vals: []int{20, 1}}, castID)

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 20)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var found bool
	var expireEvt events.ExpireEffect
	for _, e := range evts {
		if ev, ok := e.(events.ExpireEffect); ok && ev.EffectType == types.EffectConcentrating {
			found = true
			expireEvt = ev
		}
	}
	if !found {
		t.Fatal("expected ExpireEffect{EffectConcentrating} when concentration save fails")
	}
	if expireEvt.CastInstanceID != castID {
		t.Errorf("CastInstanceID: want %v, got %v", castID, expireEvt.CastInstanceID)
	}
}

// TestResolveAttackIntent_ConcentrationSave_Passed verifies a passed concentration save emits no ExpireEffect.
func TestResolveAttackIntent_ConcentrationSave_Passed(t *testing.T) {
	// SeqRNG: roll 20 (attack hits), then roll 15 (concentration check passes, DC=10 for 21 damage).
	ctx, attacker, defender := concentratingDefender(t, &testutil.SeqRNG{Vals: []int{20, 15}}, types.NewCastInstanceID())

	evts, err := eventsOf(ResolveAttackIntent(ctx, attackIntent(attacker, defender, 20)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		if ev, ok := e.(events.ExpireEffect); ok && ev.EffectType == types.EffectConcentrating {
			t.Errorf("unexpected ExpireEffect{EffectConcentrating} when concentration save passes: %v", ev)
		}
	}
}

// TestResolveAttackIntent_AfterDamage_Error verifies executeAfterDamage error propagates.
func TestResolveAttackIntent_AfterDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubAfterDamage{StubFeature: stub("test.attack.afterdamage.err"), Err: errHook}},
		nil)

	_, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender, 5))
	wantHookErr(t, err)
}
