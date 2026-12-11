package resolve

import (
	"reflect"
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	"github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

const testActivateLevelUpClass types.ClassKey = "test.resolve.activate.levelup.class"

func init() {
	registry.GlobalRegistry.Classes.MustRegister(class.ClassSpec{
		Key:  testActivateLevelUpClass,
		Name: "Test LevelUp Class",
	})
}

// activateWith builds one actor from b and returns it with a state-backed Ctx.
func activateWith(t *testing.T, b *dummies.ActorBuilder) (*state.State, *state.Actor, Ctx) {
	t.Helper()
	fac, s := newTestState(t)
	a := addActor(t, fac, s, b.HP(20), types.Pos{X: 1, Y: 1})
	return s, a, stateCtx(s, testutil.FixedRNGVal{Val: 0})
}

// TestResolveActivateIntent_Rage verifies activation produces TurnBudgetSpent + ActivateFeature + ApplyEffect{EffectRaging}.
func TestResolveActivateIntent_Rage(t *testing.T) {
	_, actor, ctx := activateWith(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	rageID := featureID(t, actor, types.FeatureRage)

	evts, err := eventsOf(ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: rageID,
	}))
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
	if eff.TargetID != actor.ID() {
		t.Errorf("ApplyEffect.TargetID: want %d, got %d", actor.ID(), eff.TargetID)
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
		name    string
		budget  types.TurnBudget
		wantErr bool
	}{
		{"before first attack", types.TurnBudget{}, false},
		{"after an attack", types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}}, true},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			_, actor, ctx := activateWith(t, dummies.Actor().
				Class(types.ClassBarbarian, 2).
				Budget(d.budget))

			evts, err := eventsOf(ResolveActivateIntent(ctx, intent.IntentActivate{
				TargetActorID:     actor.ID(),
				FeatureInstanceID: featureID(t, actor, types.FeatureRecklessAttack),
			}))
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

// TestResolveActivateIntent_Rage_NoUses verifies CanActivate blocks when every use is spent.
func TestResolveActivateIntent_Rage_NoUses(t *testing.T) {
	uses := rules.ResourceCapacity(types.ResourceRage, 1)
	_, actor, ctx := activateWith(t, dummies.Actor().
		Class(types.ClassBarbarian, 1).
		ResourceUsed(types.ClassBarbarian, types.ResourceRage, uses))

	evts, err := eventsOf(ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: featureID(t, actor, types.FeatureRage),
	}))
	if err == nil {
		t.Fatalf("expected error when no uses remain, got events %v", evts)
	}
	if !strings.Contains(err.Error(), "no uses remaining") {
		t.Errorf("want Rage's no-uses error, got %v", err)
	}
}

// TestResolveActivateIntent_Rage_ReduceEffect is the end-to-end test:
// resolve → reduce → actor is raging and one Rage use is spent.
func TestResolveActivateIntent_Rage_ReduceEffect(t *testing.T) {
	s, actor, ctx := activateWith(t, dummies.Actor().Class(types.ClassBarbarian, 1))

	route(t, s, ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: featureID(t, actor, types.FeatureRage),
	})

	if !actor.HasEffect(types.EffectRaging) {
		t.Error("actor should have EffectRaging after rage activation")
	}
	if used := actor.GetResource(types.ResourceRage).Used; used != 1 {
		t.Errorf("Rage Used: want 1, got %d", used)
	}
}

// TestResolveActivateIntent_ActorNotFound verifies error when actor is not in lookup.
func TestResolveActivateIntent_ActorNotFound(t *testing.T) {
	_, s := newTestState(t)
	_, err := ResolveActivateIntent(stateCtx(s, testutil.FixedRNGVal{Val: 0}), intent.IntentActivate{
		TargetActorID:     99,
		FeatureInstanceID: 1,
	})
	if err == nil {
		t.Fatal("expected error when actor not found")
	}
}

// TestResolveActivateIntent_MissingActivatorLookup verifies error when Ctx has no ActivatorLookup.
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
// The actor has other features, exercising the continue branch in findActivatable.
func TestResolveActivateIntent_FeatureNotFound(t *testing.T) {
	_, actor, ctx := activateWith(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: types.NewFeatureInstanceID(),
	})
	if err == nil {
		t.Fatal("expected error when feature not found")
	}
}

// TestResolveActivateIntent_FeatureNotActivatable verifies error when feature exists but is not activatable.
func TestResolveActivateIntent_FeatureNotActivatable(t *testing.T) {
	_, actor, ctx := activateWith(t, dummies.Actor())

	// Opportunity Attack is a reaction, not an activatable feature.
	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: featureID(t, actor, types.FeatureOpportunityAttack),
	})
	if err == nil {
		t.Fatal("expected error when feature is not activatable")
	}
}

// TestResolveActivateIntent_Activate_Error verifies Activate error propagates.
func TestResolveActivateIntent_Activate_Error(t *testing.T) {
	stub := &testutil.StubActivatable{
		StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.activate.error"},
		ActivateErr: errHook,
	}
	_, actor, ctx := activateWith(t, dummies.Actor().Feature(stub))

	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: stub.ID(),
	})
	wantHookErr(t, err)
}

// TestResolveActivateIntent_LevelUp verifies that LevelUpIntents produce ClassLevelGained
// and that Dispel=true produces an ExpireEffect for the activating feature.
func TestResolveActivateIntent_LevelUp(t *testing.T) {
	actorID := types.ActorID(10)
	stub := &testutil.StubActivatable{
		StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.activate.levelup"},
		ActivateResult: hooks.ActivationResult{
			LevelUpIntents: []intent.IntentLevelUp{
				{ActorID: actorID, ClassKey: testActivateLevelUpClass},
			},
			Dispel: true,
		},
	}
	fac, s := newTestState(t)
	addActor(t, fac, s, dummies.Actor().ID(actorID).HP(20).Feature(stub), types.Pos{X: 1, Y: 1})

	evts, err := eventsOf(ResolveActivateIntent(stateCtx(s, testutil.FixedRNGVal{Val: 5}), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: stub.ID(),
	}))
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
	if exp.SpawnedFeatureID != stub.ID() {
		t.Errorf("ExpireEffect.SpawnedFeatureID: want %d, got %d", stub.ID(), exp.SpawnedFeatureID)
	}
}

// TestResolveActivateIntent_LevelUp_UnknownClass_ReturnsError verifies error when LevelUpIntent references an unregistered class.
func TestResolveActivateIntent_LevelUp_UnknownClass_ReturnsError(t *testing.T) {
	actorID := types.ActorID(10)
	stub := &testutil.StubActivatable{
		StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.activate.levelup.unknown"},
		ActivateResult: hooks.ActivationResult{
			LevelUpIntents: []intent.IntentLevelUp{
				{ActorID: actorID, ClassKey: "class.not.registered"},
			},
		},
	}
	fac, s := newTestState(t)
	addActor(t, fac, s, dummies.Actor().ID(actorID).HP(20).Feature(stub), types.Pos{X: 1, Y: 1})

	_, err := ResolveActivateIntent(stateCtx(s, testutil.FixedRNGVal{Val: 0}), intent.IntentActivate{
		TargetActorID:     actorID,
		FeatureInstanceID: stub.ID(),
	})
	if err == nil {
		t.Fatal("expected error for unknown class key")
	}
}

// TestResolveActivateIntent_Activate_Cancel verifies result.Cancel returns error.
func TestResolveActivateIntent_Activate_Cancel(t *testing.T) {
	stub := &testutil.StubActivatable{
		StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.activate.cancel"},
		ActivateResult: hooks.ActivationResult{
			Cancel:       true,
			CancelReason: "test cancel",
		},
	}
	_, actor, ctx := activateWith(t, dummies.Actor().Feature(stub))

	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: stub.ID(),
	})
	if err == nil {
		t.Fatal("expected error when activation is cancelled")
	}
}

// rageThenNextTurn activates Rage on a level 1 Barbarian, then starts the
// Barbarian's next turn so the budget is fresh and the extension is unearned.
func rageThenNextTurn(t *testing.T) (*state.State, *state.Actor, Ctx) {
	t.Helper()
	s, actor, ctx := activateWith(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	route(t, s, ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: featureID(t, actor, types.FeatureRage),
	})
	applyEvents(s, []events.Event{events.TurnStarted{ActorID: actor.ID(), TurnNumber: 2}})
	return s, actor, ctx
}

func endTurn(t *testing.T, s *state.State, ctx Ctx, id types.ActorID) {
	t.Helper()
	route(t, s, ctx, intent.IntentEndTurn{TargetActorID: id})
}

// TestResolveActivateIntent_ExtendRage: the extension spends a Bonus Action,
// not a Rage use, and keeps Rage through the end of the turn.
func TestResolveActivateIntent_ExtendRage(t *testing.T) {
	s, actor, ctx := rageThenNextTurn(t)

	evts := route(t, s, ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: featureID(t, actor, types.FeatureRaging),
	})

	want := []events.Event{
		events.TurnBudgetSpent{ActorID: actor.ID(), Cost: types.CostBonusAction, Action: types.ActionActivate},
		events.ActivateFeature{TargetID: actor.ID(), InstanceID: featureID(t, actor, types.FeatureRaging), Key: types.FeatureRaging},
	}
	if !reflect.DeepEqual(evts, want) {
		t.Fatalf("events = %v, want %v", evts, want)
	}
	if used := actor.GetResource(types.ResourceRage).Used; used != 1 {
		t.Errorf("Rage Used = %d, want 1 (the extension spends no use)", used)
	}
	if !actor.TurnBudget().BonusActionUsed {
		t.Error("extension must spend the Bonus Action")
	}

	endTurn(t, s, ctx, actor.ID())
	if !actor.HasEffect(types.EffectRaging) {
		t.Error("extended Rage must survive the end of the turn")
	}
}

// TestResolveActivateIntent_ExtendRage_NoBonusAction: with the Bonus Action
// already spent the extension is rejected and changes nothing, so Rage ends
// at the end of the turn.
func TestResolveActivateIntent_ExtendRage_NoBonusAction(t *testing.T) {
	s, actor, ctx := rageThenNextTurn(t)
	applyEvents(s, []events.Event{events.TurnBudgetSpent{ActorID: actor.ID(), Cost: types.CostBonusAction}})

	evts, err := eventsOf(ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: featureID(t, actor, types.FeatureRaging),
	}))
	if err == nil {
		t.Fatalf("expected error with the Bonus Action spent, got events %v", evts)
	}
	if !strings.Contains(err.Error(), "bonus action already used") {
		t.Errorf("want a budget error, got %v", err)
	}
	if len(evts) != 0 {
		t.Errorf("events = %v, want none", evts)
	}

	endTurn(t, s, ctx, actor.ID())
	if actor.HasEffect(types.EffectRaging) {
		t.Error("unextended Rage must end at the end of the turn")
	}
}

// TestResolveActivateIntent_Rage_AlreadyRaging: Rage can't be started again
// while raging, even with a fresh Bonus Action and uses left.
func TestResolveActivateIntent_Rage_AlreadyRaging(t *testing.T) {
	_, actor, ctx := rageThenNextTurn(t)

	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{
		TargetActorID:     actor.ID(),
		FeatureInstanceID: featureID(t, actor, types.FeatureRage),
	})
	if err == nil || !strings.Contains(err.Error(), "already raging") {
		t.Errorf("want already-raging error, got %v", err)
	}
}

// TestResolveActivateIntent_Dash_NoAction: Dash with the action already used
// is refused.
func TestResolveActivateIntent_Dash_NoAction(t *testing.T) {
	used := types.TurnBudget{ActionsUsed: []types.ActionType{types.ActionAttack}}
	_, actor, ctx := activateWith(t, dummies.Actor().Budget(used))
	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{TargetActorID: actor.ID(), FeatureInstanceID: featureID(t, actor, types.FeatureDash)})
	if err == nil || !strings.Contains(err.Error(), "no action left") {
		t.Errorf("want Dash refused with the action used, got %v", err)
	}
}

// TestResolveActivateIntent_BonusActionTwice: a second Bonus Action
// activation in the same turn is rejected by the budget check, not by the
// feature's uses.
func TestResolveActivateIntent_BonusActionTwice(t *testing.T) {
	s, actor, ctx := activateWith(t, dummies.Actor().Class(types.ClassFighter, 1))
	if uses := actor.GetResource(types.ResourceSecondWind).Uses; uses < 2 {
		t.Fatalf("test needs at least 2 Second Wind uses, got %d", uses)
	}
	swID := featureID(t, actor, types.FeatureSecondWind)

	route(t, s, ctx, intent.IntentActivate{TargetActorID: actor.ID(), FeatureInstanceID: swID})
	_, err := ResolveActivateIntent(ctx, intent.IntentActivate{TargetActorID: actor.ID(), FeatureInstanceID: swID})
	if err == nil || !strings.Contains(err.Error(), "bonus action already used") {
		t.Errorf("want a budget error on the second Bonus Action, got %v", err)
	}
}
