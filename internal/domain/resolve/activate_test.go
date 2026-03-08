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

// featureActor wraps testutil.Actor with a populated feature manager.
type featureActor struct {
	*testutil.Actor
	mgr feature.Manager
}

func (a featureActor) Features() feature.Manager { return a.mgr }

// newRageActor creates a barbarian actor with Rage feature ready to use.
func newRageActor(actorID types.ActorID, barbLevel int) (featureActor, types.FeatureInstanceID) {
	rageID := types.NewFeatureInstanceID()
	rage := class.NewRage(rageID, types.ClassBarbarian)
	_ = rage.OnRest(&hooks.RestCtx{
		Actor: &testutil.Actor{
			ActorID: actorID,
			Classes: map[types.ClassKey]int{types.ClassBarbarian: barbLevel},
		},
	})
	var mgr feature.Manager
	mgr.Add(rage)
	return featureActor{
		Actor: &testutil.Actor{
			ActorID: actorID,
			Classes: map[types.ClassKey]int{types.ClassBarbarian: barbLevel},
		},
		mgr: mgr,
	}, rageID
}

func rageCtx(actor featureActor) resolve.Ctx {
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

// TestResolveActivateIntent_Rage verifies activation produces ActivateFeature + ApplyEffect{EffectRaging}.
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
	if len(evts) != 2 {
		t.Fatalf("want 2 events, got %d: %v", len(evts), evts)
	}

	act, ok := evts[0].(events.ActivateFeature)
	if !ok {
		t.Fatalf("evts[0]: want ActivateFeature, got %T", evts[0])
	}
	if act.InstanceID != rageID {
		t.Errorf("ActivateFeature.InstanceID: want %d, got %d", rageID, act.InstanceID)
	}
	if act.Key != types.FeatureRage {
		t.Errorf("ActivateFeature.Key: want %v, got %v", types.FeatureRage, act.Key)
	}

	eff, ok := evts[1].(events.ApplyEffect)
	if !ok {
		t.Fatalf("evts[1]: want ApplyEffect, got %T", evts[1])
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
	// Skip OnRest: uses=0, used=0 — CanActivate returns error immediately.
	rageID := types.NewFeatureInstanceID()
	rage := class.NewRage(rageID, types.ClassBarbarian)
	var mgr feature.Manager
	mgr.Add(rage)
	actor := featureActor{
		Actor: &testutil.Actor{ActorID: actorID},
		mgr:   mgr,
	}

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
