package resolve

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/trace"
)

func makeCtx(rng RNG, actors map[types.ActorID]*testutil.Actor) Ctx {
	return Ctx{
		RNG:  rng,
		Sink: trace.NopSink{},
		CombatantLookup: func(id types.ActorID) (Combatant, bool) {
			a, ok := actors[id]
			return a, ok
		},
		TurnEnderLookup: func(id types.ActorID) (TurnEnder, bool) {
			a, ok := actors[id]
			return a, ok
		},
		ControllerLookup: func(id types.ActorID) (controller.Controller, bool) {
			a := controller.NewAI(id)
			return a, false
		},
	}
}

func newActor(id types.ActorID, stats types.Stats) *testutil.Actor {
	w := &testutil.StubWeaponItem{ItemName: "Unarmed Strike", ItemDamage: 1}
	return testutil.NewMockActor(id).WithStats(stats).WithWeapon(w)
}

// TestResolveAttackIntent_Hit verifies that a hit produces Attack + TurnBudgetSpent events + DealDamage.
func TestResolveAttackIntent_Hit(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	// STR 10 → +0 attack mod; DEX 10 → AC 10; roll 20 = natural 20, always hits.
	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: newActor(attackerID, types.Stats{Str: 10}),
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
		DamageType: types.DamageSlashing,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expect: Targeted, Attack, TurnBudgetSpent(action), TurnBudgetSpent(attack), DealDamage
	if len(evts) != 5 {
		t.Fatalf("want 5 events, got %d: %v", len(evts), evts)
	}

	if tgt, ok := evts[0].(events.Targeted); !ok {
		t.Fatalf("evts[0]: want Targeted, got %T", evts[0])
	} else if tgt.SourceActorID != attackerID || tgt.TargetActorID != defenderID {
		t.Errorf("Targeted: want source=%d target=%d, got source=%d target=%d", attackerID, defenderID, tgt.SourceActorID, tgt.TargetActorID)
	}
	if _, ok := evts[1].(events.Attack); !ok {
		t.Fatalf("evts[1]: want Attack, got %T", evts[1])
	}

	dmg, ok := evts[4].(events.DealDamage)
	if !ok {
		t.Fatalf("evts[4]: want DealDamage, got %T", evts[4])
	}
	if dmg.Amount != 5 {
		t.Errorf("DealDamage.Amount: want 5, got %d", dmg.Amount)
	}
	if dmg.DamageType != types.DamageSlashing {
		t.Errorf("DealDamage.DamageType: want DamageSlashing, got %v", dmg.DamageType)
	}
}

// TestResolveAttackIntent_Miss verifies that a miss produces Attack + budget events but no DealDamage.
func TestResolveAttackIntent_Miss(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	// Roll 1: total = 1 + 0 = 1 < AC 10, miss.
	ctx := makeCtx(testutil.FixedRNGVal{Val: 1}, map[types.ActorID]*testutil.Actor{
		attackerID: newActor(attackerID, types.Stats{Str: 10}),
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
		DamageType: types.DamageSlashing,
	})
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

// TestResolveAttackIntent_ReduceHP is the end-to-end smoke test:
// resolve → []events.Event → state.Reduce → HP decremented.
func TestResolveAttackIntent_ReduceHP(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	f := state.Factory{}
	s, _ := f.NewState(state.StateConfig{})
	attacker, _ := f.NewActor(map[string]any{"id": attackerID, "hp": 20, "maxHp": 20})
	defender, _ := f.NewActor(map[string]any{"id": defenderID, "hp": 20, "maxHp": 20})
	s.Actors[attackerID] = attacker
	s.Actors[defenderID] = defender

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: newActor(attackerID, types.Stats{Str: 10}),
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 7,
		DamageType: types.DamageSlashing,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, e := range evts {
		state.Reduce(s, e)
	}

	def, _ := s.Actor(defenderID)
	if def.HP() != 13 {
		t.Errorf("defender HP: want 13, got %d", def.HP())
	}
}

// TestResolveAttackIntent_AttackerNotFound verifies error when attacker is not in lookup.
func TestResolveAttackIntent_AttackerNotFound(t *testing.T) {
	ctx := Ctx{
		RNG: testutil.FixedRNGVal{Val: 20},
		CombatantLookup: func(id types.ActorID) (Combatant, bool) {
			return nil, false
		},
	}
	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: 1,
		DefenderID: 2,
	})
	if err == nil {
		t.Fatal("expected error when attacker not found")
	}
}

// TestResolveAttackIntent_DefenderNotFound verifies error when defender is not in lookup.
func TestResolveAttackIntent_DefenderNotFound(t *testing.T) {
	attackerID := types.ActorID(1)
	attacker := newActor(attackerID, types.Stats{Str: 10})
	ctx := Ctx{
		RNG: testutil.FixedRNGVal{Val: 20},
		CombatantLookup: func(id types.ActorID) (Combatant, bool) {
			if id == attackerID {
				return attacker, true
			}
			return nil, false
		},
	}
	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: 2,
	})
	if err == nil {
		t.Fatal("expected error when defender not found")
	}
}

// TestResolveAttackIntent_BeforeAttack_Error verifies executeBeforeAttack error propagates.
func TestResolveAttackIntent_BeforeAttack_Error(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	hookErr := errors.New("before attack error")
	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubBeforeAttack{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Err:         hookErr,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
	})
	if err == nil {
		t.Fatal("expected error from BeforeAttack hook")
	}
}

// TestResolveAttackIntent_BeforeAttack_Cancel verifies actx.Cancel aborts the attack.
func TestResolveAttackIntent_BeforeAttack_Cancel(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubBeforeAttack{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Cancel:      true,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
	})
	if err == nil {
		t.Fatal("expected error when attack cancelled by BeforeAttack hook")
	}
}

// TestResolveAttackIntent_OnHit_Error verifies executeOnHit error propagates.
func TestResolveAttackIntent_OnHit_Error(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	hookErr := errors.New("on hit error")
	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubOnHit{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Err:         hookErr,
		})

	// Roll 20 to guarantee a hit so OnHit fires.
	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
	})
	if err == nil {
		t.Fatal("expected error from OnHit hook")
	}
}

// TestResolveAttackIntent_BeforeDamage_Error verifies executeBeforeDamage error propagates.
func TestResolveAttackIntent_BeforeDamage_Error(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	hookErr := errors.New("before damage error")
	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubBeforeDamage{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Err:         hookErr,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
	})
	if err == nil {
		t.Fatal("expected error from BeforeDamage hook")
	}
}

// TestResolveAttackIntent_DamageCancelled verifies dctx.Cancel suppresses DealDamage.
func TestResolveAttackIntent_DamageCancelled(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubBeforeDamage{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Cancel:      true,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
	})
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
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	hookErr := errors.New("modify attacking damage error")
	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubModifyAttackingDamage{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Err:         hookErr,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
	})
	if err == nil {
		t.Fatal("expected error from ModifyAttackingDamage hook")
	}
}

// TestResolveAttackIntent_ModifyIncomingDamage_Error verifies executeModifyDamage defender error propagates.
func TestResolveAttackIntent_ModifyIncomingDamage_Error(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	hookErr := errors.New("modify incoming damage error")
	defender := newActor(defenderID, types.Stats{Dex: 10}).
		WithFeature(&testutil.StubModifyIncomingDamage{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Err:         hookErr,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: newActor(attackerID, types.Stats{Str: 10}),
		defenderID: defender,
	})

	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
	})
	if err == nil {
		t.Fatal("expected error from ModifyIncomingDamage hook")
	}
}

// TestResolveAttackIntent_ConvertDamageType verifies dctx.ConvertTo replaces the damage type.
func TestResolveAttackIntent_ConvertDamageType(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubModifyAttackingDamage{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			ConvertTo:   types.DamageFire,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	evts, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
		DamageType: types.DamageSlashing,
	})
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

// TestResolveAttackIntent_ConcentrationSave_Failed verifies a failed concentration save emits ExpireEffect.
func TestResolveAttackIntent_ConcentrationSave_Failed(t *testing.T) {
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	castID := types.NewCastInstanceID()
	feat, err := reg.NewWithParams(types.FeatureConcentrating, map[string]any{"castInstanceID": uint64(castID)}, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}

	// SeqRNG: roll 20 (attack hits), then roll 1 (concentration check fails, DC=10 with BaseDamage=20).
	rng := &testutil.SeqRNG{Vals: []int{20, 1}}
	defender := newActor(defenderID, types.Stats{Con: 10}).WithFeature(feat)

	ctx := makeCtx(rng, map[types.ActorID]*testutil.Actor{
		attackerID: newActor(attackerID, types.Stats{Str: 10}),
		defenderID: defender,
	})

	evts, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 20,
		DamageType: types.DamageSlashing,
	})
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
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	feat, err := reg.NewWithParams(types.FeatureConcentrating, nil, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}

	// SeqRNG: roll 20 (attack hits), then roll 15 (concentration check passes, DC=10 with BaseDamage=20).
	rng := &testutil.SeqRNG{Vals: []int{20, 15}}
	defender := newActor(defenderID, types.Stats{Con: 10}).WithFeature(feat)

	ctx := makeCtx(rng, map[types.ActorID]*testutil.Actor{
		attackerID: newActor(attackerID, types.Stats{Str: 10}),
		defenderID: defender,
	})

	evts, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 20,
		DamageType: types.DamageSlashing,
	})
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
	attackerID := types.ActorID(1)
	defenderID := types.ActorID(2)

	hookErr := errors.New("after damage error")
	attacker := newActor(attackerID, types.Stats{Str: 10}).
		WithFeature(&testutil.StubAfterDamage{
			StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID()},
			Err:         hookErr,
		})

	ctx := makeCtx(testutil.FixedRNGVal{Val: 20}, map[types.ActorID]*testutil.Actor{
		attackerID: attacker,
		defenderID: newActor(defenderID, types.Stats{Dex: 10}),
	})

	_, err := ResolveAttackIntent(ctx, intent.IntentAttack{
		AttackerID: attackerID,
		DefenderID: defenderID,
		BaseDamage: 5,
	})
	if err == nil {
		t.Fatal("expected error from AfterDamage hook")
	}
}
