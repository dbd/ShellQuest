package resolve_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/resolve"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newRageActor(actorID types.ActorID, barbLevel int) (*testutil.Actor, types.FeatureInstanceID) {
	actor := (&testutil.Actor{ActorID: actorID}).
		WithClasses(map[types.ClassKey]int{types.ClassBarbarian: barbLevel})

	rageID := types.NewFeatureInstanceID()
	rage := class.NewRage(rageID, types.ClassBarbarian)
	_ = rage.OnRest(&hooks.RestCtx{Actor: actor})

	return actor.WithFeature(rage), rageID
}

func rageCtx(actor *testutil.Actor) resolve.Ctx {
	return resolve.Ctx{
		RNG: fixedRNG{0},
		ActorLookup: func(id types.ActorID) (resolve.Combatant, bool) {
			if id == actor.ActorID {
				return actor, true
			}
			return nil, false
		},
	}
}

// TestResolveActivateIntent_Rage verifies activation produces TurnBudgetSpent + ActivateFeature + ApplyEffect{EffectRaging}.
func TestResolveActivateIntent_Rage(t *testing.T) {
	actorID := types.ActorID(10)
	actor, rageID := newRageActor(actorID, 1)

	evts, err := resolve.ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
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
}

// TestResolveActivateIntent_Rage_NoUses verifies CanActivate blocks when no uses remain.
func TestResolveActivateIntent_Rage_NoUses(t *testing.T) {
	actorID := types.ActorID(10)
	// Skip OnRest: uses=0 — CanActivate returns error immediately.
	rageID := types.NewFeatureInstanceID()
	rage := class.NewRage(rageID, types.ClassBarbarian)
	actor := (&testutil.Actor{ActorID: actorID}).WithFeature(rage)

	_, err := resolve.ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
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

	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	sf := state.Factory{FeatureRegistry: reg}
	s, _ := sf.NewState(state.StateConfig{})
	stateActor, _ := sf.NewActor(state.ActorConfig{ActorID: actorID, Hp: 20, Maxhp: 20})
	s.Actors[actorID] = stateActor

	evts, err := resolve.ResolveActivateIntent(rageCtx(actor), intent.IntentActivate{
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
