package resolve

import (
	"slices"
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

func attackIntent(attacker, defender *state.Actor) intent.IntentAttack {
	return intent.IntentAttack{AttackerID: attacker.ID(), DefenderID: defender.ID(), Cost: []types.ActionCost{types.CostAction, types.CostAttack}}
}

// attackRoll resolves the attack and returns the attack-roll stage it
// schedules, with base slashing damage added to the weapon's.
func attackRoll(t *testing.T, ctx Ctx, attacker, defender *state.Actor, base int) intent.IntentAttackRoll {
	t.Helper()
	res, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender))
	if err != nil {
		t.Fatalf("ResolveAttackIntent: %v", err)
	}
	if len(res.Next) != 1 {
		t.Fatalf("want one follow-up, got %+v", res.Next)
	}
	r, ok := res.Next[0].(intent.IntentAttackRoll)
	if !ok {
		t.Fatalf("want IntentAttackRoll, got %T", res.Next[0])
	}
	r.Damage.Base = base
	r.Damage.Type = types.DamageSlashing
	return r
}

// hitEvents resolves the attack and then its attack-roll stage, returning the
// stage's events.
func hitEvents(t *testing.T, ctx Ctx, attacker, defender *state.Actor, base int) ([]events.Event, error) {
	t.Helper()
	return eventsOf(ResolveAttackRollIntent(ctx, attackRoll(t, ctx, attacker, defender, base)))
}

func dealsDamage(evts []events.Event) bool {
	for _, e := range evts {
		if _, ok := e.(events.DealDamage); ok {
			return true
		}
	}
	return false
}

// countRNG returns val and counts its rolls.
type countRNG struct {
	val, n int
}

func (r *countRNG) Roll(int) int { r.n++; return r.val }

// TestResolveAttackIntent_SpendsThenAttacks: the cost is spent first, then
// Targeted and events.Attack carrying the roll and the operation; the
// attack-roll stage is scheduled and no damage is decided.
func TestResolveAttackIntent_SpendsThenAttacks(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)
	ctx.OperationID = 7

	res, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	evts := res.Events
	if len(evts) != 4 {
		t.Fatalf("want 4 events, got %d: %v", len(evts), evts)
	}
	for i, c := range []types.ActionCost{types.CostAction, types.CostAttack} {
		if got, ok := evts[i].(events.TurnBudgetSpent); !ok || got.Cost != c {
			t.Errorf("evts[%d]: want TurnBudgetSpent %v, got %+v", i, c, evts[i])
		}
	}
	if tgt, ok := evts[2].(events.Targeted); !ok || tgt.SourceActorID != attacker.ID() || tgt.TargetActorID != defender.ID() {
		t.Errorf("evts[2]: want Targeted, got %+v", evts[2])
	}
	atk, ok := evts[3].(events.Attack)
	if !ok {
		t.Fatalf("evts[3]: want Attack, got %T", evts[3])
	}
	if atk.OperationID != 7 || !slices.Equal(atk.Cost, attackIntent(attacker, defender).Cost) || !atk.Roll.Natural20 || atk.Roll.RawRoll != 20 {
		t.Errorf("Attack: want operation 7, the intent's cost and the natural 20, got %+v", atk)
	}
	roll, ok := res.Next[0].(intent.IntentAttackRoll)
	if !ok || roll.Roll.RawRoll != 20 || !roll.Damage.Tags.Has(types.AttackWeapon) {
		t.Errorf("want the weapon attack's roll stage, got %+v", res.Next)
	}
}

// TestResolveAttackIntent_NoDamageBeforeWindow: the first stage rolls only the
// d20; damage is rolled by the attack-roll stage.
func TestResolveAttackIntent_NoDamageBeforeWindow(t *testing.T) {
	rng := &countRNG{val: 20}
	_, ctx, attacker, defender := attackState(t, rng, nil, nil)

	res, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dealsDamage(res.Events) || rng.n != 1 {
		t.Errorf("want only the d20 rolled and no damage, got %d rolls and %v", rng.n, res.Events)
	}
}

// TestResolveAttackIntent_SpendsWhatItNames: the attack spends exactly the
// costs on the intent, in order.
func TestResolveAttackIntent_SpendsWhatItNames(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)
	i := attackIntent(attacker, defender)
	i.Cost = []types.ActionCost{types.CostBonusAction}

	res, err := ResolveAttackIntent(ctx, i)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var spent []types.ActionCost
	for _, e := range res.Events {
		if s, ok := e.(events.TurnBudgetSpent); ok {
			spent = append(spent, s.Cost)
		}
	}
	if !slices.Equal(spent, i.Cost) {
		t.Errorf("want %v spent, got %v", i.Cost, spent)
	}
}

// TestResolveAttackIntent_EveryCostMustBePayable: one cost the attacker can't
// pay refuses the attack, even when the others can be paid.
func TestResolveAttackIntent_EveryCostMustBePayable(t *testing.T) {
	fac, s := newTestState(t)
	attacker := addActor(t, fac, s, dummies.Actor().HP(20).Budget(types.TurnBudget{ReactionUsed: true}), types.Pos{X: 1, Y: 1})
	defender := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 2, Y: 1})
	i := attackIntent(attacker, defender)
	i.Cost = []types.ActionCost{types.CostAction, types.CostReaction}
	if _, err := ResolveAttackIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), i); err == nil {
		t.Error("want the attack refused with the reaction already used")
	}
}

// TestResolveAttackIntent_OutOfAttacks: an attacker with no action left can't
// attack.
func TestResolveAttackIntent_OutOfAttacks(t *testing.T) {
	fac, s := newTestState(t)
	attacker := addActor(t, fac, s, dummies.Actor().HP(20).Budget(types.TurnBudget{ActionsUsed: 1, AttacksUsed: 1}), types.Pos{X: 1, Y: 1})
	defender := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 2, Y: 1})
	if _, err := ResolveAttackIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), attackIntent(attacker, defender)); err == nil {
		t.Error("want the attack refused with no action left")
	}
}

// TestResolveAttackIntent_NoCost_SpendsNothing: an attack already paid for,
// such as an Opportunity Attack, rolls the same way and leaves the budget
// alone, even when the attacker has no action.
func TestResolveAttackIntent_NoCost_SpendsNothing(t *testing.T) {
	fac, s := newTestState(t)
	attacker := addActor(t, fac, s, dummies.Actor().HP(20).Budget(types.TurnBudget{ActionsUsed: 1, AttacksUsed: 1}), types.Pos{X: 1, Y: 1})
	defender := addActor(t, fac, s, dummies.Actor().HP(20), types.Pos{X: 2, Y: 1})

	res, err := ResolveAttackIntent(stateCtx(s, testutil.FixedRNGVal{Val: 20}), intent.IntentAttack{AttackerID: attacker.ID(), DefenderID: defender.ID()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, e := range res.Events {
		if _, ok := e.(events.TurnBudgetSpent); ok {
			t.Errorf("want nothing spent, got %v", res.Events)
		}
	}
	if len(res.Events) != 2 || len(res.Next) != 1 {
		t.Errorf("want an attack and its roll stage, got %+v", res)
	}
}

// TestResolveAttackRollIntent_Hit verifies a hit deals the weapon's and the
// base damage.
func TestResolveAttackRollIntent_Hit(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)

	evts, err := hitEvents(t, ctx, attacker, defender, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(evts) != 1 {
		t.Fatalf("want only DealDamage, got %v", evts)
	}
	dmg := evts[0].(events.DealDamage)
	if want := 5 + unarmedDamage; dmg.Amount != want {
		t.Errorf("DealDamage.Amount: want %d, got %d", want, dmg.Amount)
	}
	if dmg.DamageType != types.DamageSlashing {
		t.Errorf("DealDamage.DamageType: want DamageSlashing, got %v", dmg.DamageType)
	}
}

// TestResolveAttackRollIntent_Miss verifies a miss returns no events.
func TestResolveAttackRollIntent_Miss(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 1}, nil, nil)

	evts, err := hitEvents(t, ctx, attacker, defender, 5)
	if err != nil || len(evts) != 0 {
		t.Errorf("want no events on a miss, got %v, %v", evts, err)
	}
}

// TestResolveAttackRollIntent_Natural1_HighModifierMisses verifies a natural 1
// misses even when the total meets the defender's AC.
func TestResolveAttackRollIntent_Natural1_HighModifierMisses(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 1},
		[]feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.nat1.bonus"), HitBonus: 15}},
		nil)

	evts, err := hitEvents(t, ctx, attacker, defender, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dealsDamage(evts) {
		t.Fatal("natural 1 dealt damage: want a miss")
	}
}

// TestResolveAttackRollIntent_Natural20_HighACHits verifies a natural 20 hits
// even when the total is below the defender's AC.
func TestResolveAttackRollIntent_Natural20_HighACHits(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil,
		[]feature.Feature{&testutil.StubModifyAC{StubFeature: stub("test.attack.nat20.ac"), AC: 30}})

	evts, err := hitEvents(t, ctx, attacker, defender, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !dealsDamage(evts) {
		t.Fatal("natural 20 against AC 30 dealt no damage: want a hit")
	}
}

// TestResolveAttackIntent_SuccessIsTheHit: the roll on events.Attack carries
// the roller's hit decision in Success, which the hit-by-attack trigger reads.
// A natural 20 hits and a natural 1 misses, whatever the total.
func TestResolveAttackIntent_SuccessIsTheHit(t *testing.T) {
	cases := []struct {
		name         string
		rng          int
		attackerFeat []feature.Feature
		defenderFeat []feature.Feature
		want         bool
	}{
		{"total meets AC", 10, nil, nil, true},
		{"total below AC", 9, nil, nil, false},
		{"natural 20 below AC", 20, nil, []feature.Feature{&testutil.StubModifyAC{StubFeature: stub("test.attack.success.ac"), AC: 30}}, true},
		{"natural 1 above AC", 1, []feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.success.bonus"), HitBonus: 15}}, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: tc.rng}, tc.attackerFeat, tc.defenderFeat)
			res, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			atk := res.Events[indexOfType[events.Attack](res.Events)].(events.Attack)
			if atk.Roll.Success != tc.want {
				t.Errorf("Success = %v, want %v (roll %+v)", atk.Roll.Success, tc.want, atk.Roll)
			}
		})
	}
}

// TestResolveAttackRollIntent_HitBonusReachesRoll verifies a BeforeAttack
// to-hit bonus is part of the roll: with a +0 modifier, a 5 misses AC 10
// unless the bonus applies.
func TestResolveAttackRollIntent_HitBonusReachesRoll(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 5},
		[]feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.hitbonus"), HitBonus: 5}},
		nil)

	evts, err := hitEvents(t, ctx, attacker, defender, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !dealsDamage(evts) {
		t.Fatal("roll 5 + bonus 5 against AC 10 dealt no damage: want a hit")
	}
}

// TestResolveAttackRollIntent_UsesCurrentAC: AC raised after the roll, as
// Shield does in the attack's window, turns a hit into a miss without a
// reroll.
func TestResolveAttackRollIntent_UsesCurrentAC(t *testing.T) {
	shield := &testutil.StubModifyAC{StubFeature: stub("test.attack.shield")}
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 12}, nil, []feature.Feature{shield})
	shield.AC = 10
	r := attackRoll(t, ctx, attacker, defender, 5)

	shield.AC = 15
	evts, err := eventsOf(ResolveAttackRollIntent(ctx, r))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dealsDamage(evts) {
		t.Errorf("12 against AC raised to 15 dealt damage: want a miss, got %v", evts)
	}
}

// TestResolveAttackRollIntent_DeadDefender: a defender killed before the roll
// stage, such as in the attack's window, takes no damage.
func TestResolveAttackRollIntent_DeadDefender(t *testing.T) {
	s, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)
	r := attackRoll(t, ctx, attacker, defender, 5)
	applyEvents(s, []events.Event{events.DealDamage{AttackerID: attacker.ID(), DefenderID: defender.ID(), Amount: 100}})

	evts, err := eventsOf(ResolveAttackRollIntent(ctx, r))
	if err != nil || len(evts) != 0 {
		t.Errorf("want nothing for a dead defender, got %v, %v", evts, err)
	}
}

// TestResolveAttackRollIntent_DeadAttackerStillLands: an attack already made
// lands even if its attacker dies before the roll stage.
func TestResolveAttackRollIntent_DeadAttackerStillLands(t *testing.T) {
	s, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)
	r := attackRoll(t, ctx, attacker, defender, 5)
	applyEvents(s, []events.Event{events.DealDamage{AttackerID: defender.ID(), DefenderID: attacker.ID(), Amount: 100}})

	evts, err := eventsOf(ResolveAttackRollIntent(ctx, r))
	if err != nil || !dealsDamage(evts) {
		t.Errorf("want the attack to land, got %v, %v", evts, err)
	}
}

// TestResolveAttackIntent_ReduceHP is the end-to-end test:
// resolve → reduce → defender HP decremented and the attacker's budget spent.
func TestResolveAttackIntent_ReduceHP(t *testing.T) {
	s, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20}, nil, nil)

	route(t, s, ctx, attackIntent(attacker, defender))

	if want := 20 - unarmedDamage; defender.HP() != want {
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
		Cost:       []types.ActionCost{types.CostAction, types.CostAttack},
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
		Cost:       []types.ActionCost{types.CostAction, types.CostAttack},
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

	_, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender))
	wantHookErr(t, err)
}

// TestResolveAttackIntent_BeforeAttack_Cancel verifies actx.Cancel aborts the attack.
func TestResolveAttackIntent_BeforeAttack_Cancel(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubBeforeAttack{StubFeature: stub("test.attack.beforeattack.cancel"), Cancel: true}},
		nil)

	if _, err := ResolveAttackIntent(ctx, attackIntent(attacker, defender)); err == nil {
		t.Fatal("expected error when attack cancelled by BeforeAttack hook")
	}
}

// TestResolveAttackRollIntent_OnHit_Error verifies executeOnHit error propagates.
func TestResolveAttackRollIntent_OnHit_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubOnHit{StubFeature: stub("test.attack.onhit.err"), Err: errHook}},
		nil)

	_, err := hitEvents(t, ctx, attacker, defender, 5)
	wantHookErr(t, err)
}

// TestResolveAttackRollIntent_BeforeDamage_Error verifies executeBeforeDamage error propagates.
func TestResolveAttackRollIntent_BeforeDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubBeforeDamage{StubFeature: stub("test.attack.beforedamage.err"), Err: errHook}},
		nil)

	_, err := hitEvents(t, ctx, attacker, defender, 5)
	wantHookErr(t, err)
}

// TestResolveAttackRollIntent_DamageCancelled verifies dctx.Cancel suppresses DealDamage.
func TestResolveAttackRollIntent_DamageCancelled(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubBeforeDamage{StubFeature: stub("test.attack.beforedamage.cancel"), Cancel: true}},
		nil)

	evts, err := hitEvents(t, ctx, attacker, defender, 5)
	if err == nil {
		t.Fatalf("expected error but didn't get one")
	}
	if dealsDamage(evts) {
		t.Error("expected no DealDamage when damage is cancelled")
	}
}

// TestResolveAttackRollIntent_ModifyAttackingDamage_Error verifies executeModifyDamage attacker error propagates.
func TestResolveAttackRollIntent_ModifyAttackingDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubModifyAttackingDamage{StubFeature: stub("test.attack.modifyattacking.err"), Err: errHook}},
		nil)

	_, err := hitEvents(t, ctx, attacker, defender, 5)
	wantHookErr(t, err)
}

// TestResolveAttackRollIntent_ModifyIncomingDamage_Error verifies executeModifyDamage defender error propagates.
func TestResolveAttackRollIntent_ModifyIncomingDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		nil,
		[]feature.Feature{&testutil.StubModifyIncomingDamage{StubFeature: stub("test.attack.modifyincoming.err"), Err: errHook}})

	_, err := hitEvents(t, ctx, attacker, defender, 5)
	wantHookErr(t, err)
}

// TestResolveAttackRollIntent_ConvertDamageType verifies dctx.ConvertTo replaces the damage type.
func TestResolveAttackRollIntent_ConvertDamageType(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubModifyAttackingDamage{StubFeature: stub("test.attack.convert"), ConvertTo: types.DamageFire}},
		nil)

	evts, err := hitEvents(t, ctx, attacker, defender, 5)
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

// TestResolveAttackRollIntent_ConcentrationSave_Failed verifies a failed concentration save emits ExpireEffect.
func TestResolveAttackRollIntent_ConcentrationSave_Failed(t *testing.T) {
	castID := types.NewCastInstanceID()
	// SeqRNG: roll 20 (attack hits), then roll 1 (concentration check fails, DC=10 for 21 damage).
	ctx, attacker, defender := concentratingDefender(t, &testutil.SeqRNG{Vals: []int{20, 1}}, castID)

	evts, err := hitEvents(t, ctx, attacker, defender, 20)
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

// TestResolveAttackRollIntent_ConcentrationSave_Passed verifies a passed concentration save emits no ExpireEffect.
func TestResolveAttackRollIntent_ConcentrationSave_Passed(t *testing.T) {
	// SeqRNG: roll 20 (attack hits), then roll 15 (concentration check passes, DC=10 for 21 damage).
	ctx, attacker, defender := concentratingDefender(t, &testutil.SeqRNG{Vals: []int{20, 15}}, types.NewCastInstanceID())

	evts, err := hitEvents(t, ctx, attacker, defender, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, e := range evts {
		if ev, ok := e.(events.ExpireEffect); ok && ev.EffectType == types.EffectConcentrating {
			t.Errorf("unexpected ExpireEffect{EffectConcentrating} when concentration save passes: %v", ev)
		}
	}
}

// TestResolveAttackRollIntent_AfterDamage_Error verifies executeAfterDamage error propagates.
func TestResolveAttackRollIntent_AfterDamage_Error(t *testing.T) {
	_, ctx, attacker, defender := attackState(t, testutil.FixedRNGVal{Val: 20},
		[]feature.Feature{&testutil.StubAfterDamage{StubFeature: stub("test.attack.afterdamage.err"), Err: errHook}},
		nil)

	_, err := hitEvents(t, ctx, attacker, defender, 5)
	wantHookErr(t, err)
}
