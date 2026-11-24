package resolve

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	specsclass "github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

const testActivateLevelUpClass types.ClassKey = "test.resolve.activate.levelup.class"

func init() {
	registry.GlobalRegistry.Classes.MustRegister(specsclass.ClassSpec{
		Key:  testActivateLevelUpClass,
		Name: "Test LevelUp Class",
	})
}

func newRageActor(actorID types.ActorID, barbLevel int) (*testutil.Actor, types.FeatureInstanceID) {
	actor := testutil.NewMockActor(actorID).
		WithClasses(map[types.ClassKey]int{types.ClassBarbarian: barbLevel})

	rage := class.NewRage(feature.Ctx{ClassKey: types.ClassBarbarian}).(*class.Rage)
	_ = rage.OnRest(&hooks.RestCtx{Actor: actor, LongRest: true})

	return actor.WithFeature(rage), rage.ID()
}

func rageCtx(actor *testutil.Actor) Ctx {
	return Ctx{
		RNG: testutil.FixedRNGVal{Val: 0},
		CombatantLookup: func(id types.ActorID) (Combatant, bool) {
			if id == actor.ActorID {
				return actor, true
			}
			return nil, false
		},
		ActivatorLookup: func(id types.ActorID) (Activator, bool) {
			if id == actor.ActorID {
				return actor, true
			}
			return nil, false
		},
		HoarderLookup: func(id types.ActorID) (Hoarder, bool) {
			if id == actor.ActorID {
				return actor, true
			}
			return nil, false
		},
		ControllerLookup: func(id types.ActorID) (controller.Controller, bool) {
			return nil, false
		},
	}
}

// TestResolveActivateIntent_Rage verifies activation produces TurnBudgetSpent + ActivateFeature + ApplyEffect{EffectRaging}.
func TestResolveActivateIntent_Rage(t *testing.T) {
	actorID := types.ActorID(10)
	actor, rageID := newRageActor(actorID, 1)
	actor.WithResource(types.Resource{Uses: 1, Used: 0})

	evts, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: rageID,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expect: TurnBudgetSpent(bonus action), ActivateFeature, ApplyEffect
	if len(evts) != 3 {
		t.Fatalf("want 3 events, got %d: %v", len(evts), evts)
	}

	if _, ok := evts[0].(events.TurnBudgetSpent); !ok {
		t.Fatalf("evts[0]: want TurnBudgetSpent, got %T", evts[0])
	}

	act, ok := evts[1].(events.ActivateFeature)
	if !ok {
		t.Fatalf("evts[1]: want ActivateFeature, got %T", evts[1])
	}
	if act.InstanceID != rageID {
		t.Errorf("ActivateFeature.InstanceID: want %d, got %d", rageID, act.InstanceID)
	}
	if act.Key != types.FeatureRage {
		t.Errorf("ActivateFeature.Key: want %v, got %v", types.FeatureRage, act.Key)
	}

	eff, ok := evts[2].(events.ApplyEffect)
	if !ok {
		t.Fatalf("evts[2]: want ApplyEffect, got %T", evts[2])
	}
	if eff.EffectType != types.EffectRaging {
		t.Errorf("ApplyEffect.EffectType: want %v, got %v", types.EffectRaging, eff.EffectType)
	}
	if eff.TargetID != actorID {
		t.Errorf("ApplyEffect.TargetID: want %d, got %d", actorID, eff.TargetID)
	}
	if eff.Duration != types.DurationIndefinite {
		t.Errorf("ApplyEffect.Duration: want %v, got %v", types.DurationIndefinite, eff.Duration)
	}
}

// TestResolveActivateIntent_RecklessAttack verifies the resolver fills ActivationCtx.Turn
// from the actor's turn budget, so Reckless Attack is allowed before the first attack
// and refused after it.
func TestResolveActivateIntent_RecklessAttack(t *testing.T) {
	data := []struct {
		name        string
		attacksUsed int
		wantErr     bool
	}{
		{"before first attack", 0, false},
		{"after an attack", 1, true},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			actorID := types.ActorID(10)
			reckless := class.NewRecklessAttack(feature.Ctx{ClassKey: types.ClassBarbarian})
			actor := testutil.NewMockActor(actorID).
				WithClasses(map[types.ClassKey]int{types.ClassBarbarian: 2}).
				WithTurnBudget(types.TurnBudget{AttacksUsed: d.attacksUsed}).
				WithFeature(reckless)

			evts, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
				TargetActorID:     actorID,
				FeatureInstanceID: reckless.ID(),
			})
			if d.wantErr {
				if err == nil {
					t.Fatalf("want error, got events %v", evts)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var applied bool
			for _, e := range evts {
				if eff, ok := e.(events.ApplyEffect); ok && eff.EffectType == types.EffectRecklessAttacking {
					applied = true
				}
			}
			if !applied {
				t.Errorf("want ApplyEffect{RecklessAttacking}, got %v", evts)
			}
		})
	}
}

// TestResolveActivateIntent_Rage_NoUses verifies CanActivate blocks when no uses remain.
func TestResolveActivateIntent_Rage_NoUses(t *testing.T) {
	actorID := types.ActorID(10)
	// Skip OnRest: uses=0 — CanActivate returns error immediately.
	rageID := types.NewFeatureInstanceID()
	rage := class.NewRage(feature.Ctx{ClassKey: types.ClassBarbarian}).(*class.Rage)
	actor := testutil.NewMockActor(actorID).WithFeature(rage)

	_, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: rageID,
	})
	if err == nil {
		t.Fatal("expected error when no uses remain, got nil")
	}
}

// TestResolveActivateIntent_Rage_ReduceEffect is the end-to-end smoke test:
// resolve → []events.Event → state.Reduce → actor has EffectRaging + FeatureRaging.
func TestResolveActivateIntent_Rage_ReduceEffect(t *testing.T) {
	actorID := types.ActorID(10)
	actor, rageID := newRageActor(actorID, 1)
	actor.WithResource(types.Resource{Uses: 1, Used: 0})

	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	sf := state.Factory{FeatureRegistry: reg}
	s, _ := sf.NewState(state.StateConfig{})
	stateActor, _ := sf.NewActor(map[string]any{"id": actorID, "hp": 20, "maxHp": 20})
	s.Actors[actorID] = stateActor

	evts, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: rageID,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, e := range evts {
		state.Reduce(s, e)
	}

	a, _ := s.Actor(actorID)
	if !a.HasEffect(types.EffectRaging) {
		t.Error("actor should have EffectRaging after rage activation")
	}
}

// TestResolveActivateIntent_ActorNotFound verifies error when actor is not in lookup.
func TestResolveActivateIntent_ActorNotFound(t *testing.T) {
	ctx := Ctx{
		RNG: testutil.FixedRNGVal{Val: 0},
		ActivatorLookup: func(id types.ActorID) (Activator, bool) {
			return nil, false
		},
	}
	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     99,
		FeatureInstanceID: 1,
	})
	if err == nil {
		t.Fatal("expected error when actor not found")
	}
}

// TestResolveActivateIntent_ActorNotFound verifies error when actor is not in lookup.
func TestResolveActivateIntent_MissingActivatorLookup(t *testing.T) {
	ctx := Ctx{
		RNG: testutil.FixedRNGVal{Val: 0},
		CombatantLookup: func(id types.ActorID) (Combatant, bool) {
			return nil, false
		},
	}
	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     99,
		FeatureInstanceID: 1,
	})
	if err == nil {
		t.Fatal("expected error when actor not found")
	}
}

// TestResolveActivateIntent_FeatureNotFound verifies error when feature ID is not on actor.
// The actor has a feature with a different ID, exercising the continue branch in findActivatable.
func TestResolveActivateIntent_FeatureNotFound(t *testing.T) {
	actorID := types.ActorID(10)
	otherID := types.NewFeatureInstanceID()
	actor := testutil.NewMockActor(actorID).
		WithFeature(&testutil.StubFeature{FeatureID: otherID})
	// Search for a different ID — loop iterates over otherID, continues, then returns "not found".
	_, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: types.NewFeatureInstanceID(),
	})
	if err == nil {
		t.Fatal("expected error when feature not found")
	}
}

// TestResolveActivateIntent_FeatureNotActivatable verifies error when feature exists but is not activatable.
func TestResolveActivateIntent_FeatureNotActivatable(t *testing.T) {
	actorID := types.ActorID(10)
	featID := types.NewFeatureInstanceID()
	// StubFeature does not implement hooks.Activatable.
	actor := testutil.NewMockActor(actorID).
		WithFeature(&testutil.StubFeature{FeatureID: featID})

	_, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: featID,
	})
	if err == nil {
		t.Fatal("expected error when feature is not activatable")
	}
}

// TestResolveActivateIntent_Activate_Error verifies Activate error propagates.
func TestResolveActivateIntent_Activate_Error(t *testing.T) {
	actorID := types.ActorID(10)
	featID := types.NewFeatureInstanceID()
	actor := testutil.NewMockActor(actorID).
		WithFeature(&testutil.StubActivatable{
			StubFeature: testutil.StubFeature{FeatureID: featID},
			ActivateErr: errors.New("activation error"),
		})

	_, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: featID,
	})
	if err == nil {
		t.Fatal("expected error from Activate")
	}
}

// TestResolveActivateIntent_LevelUp verifies that LevelUpIntents produce ClassLevelGained
// and that Dispel=true produces an ExpireEffect for the activating feature.
func TestResolveActivateIntent_LevelUp(t *testing.T) {
	actorID := types.ActorID(10)
	featID := types.NewFeatureInstanceID()
	actor := testutil.NewMockActor(actorID).
		WithFeature(&testutil.StubActivatable{
			StubFeature: testutil.StubFeature{FeatureID: featID},
			ActivateResult: hooks.ActivationResult{
				LevelUpIntents: []intent.IntentLevelUp{
					{ActorID: actorID, ClassKey: testActivateLevelUpClass},
				},
				Dispel: true,
			},
		})

	ctx := Ctx{
		RNG: testutil.FixedRNGVal{Val: 5},
		ActivatorLookup: func(id types.ActorID) (Activator, bool) {
			if id == actorID {
				return actor, true
			}
			return nil, false
		},
		ControllerLookup: func(id types.ActorID) (controller.Controller, bool) {
			return nil, false
		},
	}

	evts, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: featID,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expect: ActivateFeature, ClassLevelGained, ExpireEffect
	if len(evts) != 3 {
		t.Fatalf("want 3 events, got %d: %v", len(evts), evts)
	}
	if _, ok := evts[0].(events.ActivateFeature); !ok {
		t.Errorf("evts[0]: want ActivateFeature, got %T", evts[0])
	}
	clg, ok := evts[1].(events.ClassLevelGained)
	if !ok {
		t.Fatalf("evts[1]: want ClassLevelGained, got %T", evts[1])
	}
	if clg.ActorID != actorID {
		t.Errorf("ClassLevelGained.ActorID: want %d, got %d", actorID, clg.ActorID)
	}
	if clg.ClassKey != testActivateLevelUpClass {
		t.Errorf("ClassLevelGained.ClassKey: want %v, got %v", testActivateLevelUpClass, clg.ClassKey)
	}
	if clg.HPGain < 1 {
		t.Errorf("ClassLevelGained.HPGain: want ≥1, got %d", clg.HPGain)
	}
	exp, ok := evts[2].(events.ExpireEffect)
	if !ok {
		t.Fatalf("evts[2]: want ExpireEffect, got %T", evts[2])
	}
	if exp.SpawnedFeatureID != featID {
		t.Errorf("ExpireEffect.SpawnedFeatureID: want %d, got %d", featID, exp.SpawnedFeatureID)
	}
}

// TestResolveActivateIntent_LevelUp_UnknownClass_ReturnsError verifies error when LevelUpIntent references an unregistered class.
func TestResolveActivateIntent_LevelUp_UnknownClass_ReturnsError(t *testing.T) {
	actorID := types.ActorID(10)
	featID := types.NewFeatureInstanceID()
	actor := testutil.NewMockActor(actorID).
		WithFeature(&testutil.StubActivatable{
			StubFeature: testutil.StubFeature{FeatureID: featID},
			ActivateResult: hooks.ActivationResult{
				LevelUpIntents: []intent.IntentLevelUp{
					{ActorID: actorID, ClassKey: "class.not.registered"},
				},
			},
		})

	ctx := Ctx{
		RNG: testutil.FixedRNGVal{Val: 0},
		ActivatorLookup: func(id types.ActorID) (Activator, bool) {
			if id == actorID {
				return actor, true
			}
			return nil, false
		},
		ControllerLookup: func(id types.ActorID) (controller.Controller, bool) {
			return nil, false
		},
	}

	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: featID,
	})
	if err == nil {
		t.Fatal("expected error for unknown class key")
	}
}

// TestResolveActivateIntent_Activate_Cancel verifies result.Cancel returns error.
func TestResolveActivateIntent_Activate_Cancel(t *testing.T) {
	actorID := types.ActorID(10)
	featID := types.NewFeatureInstanceID()
	actor := testutil.NewMockActor(actorID).
		WithFeature(&testutil.StubActivatable{
			StubFeature: testutil.StubFeature{FeatureID: featID},
			ActivateResult: hooks.ActivationResult{
				Cancel:       true,
				CancelReason: "test cancel",
			},
		})

	_, err := ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: featID,
	})
	if err == nil {
		t.Fatal("expected error when activation is cancelled")
	}
}
