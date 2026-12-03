package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/types"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

// newStateWithRaging returns a State where actorID already has EffectRaging applied.
func newStateWithRaging(t *testing.T, actorID types.ActorID) *State {
	t.Helper()
	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f := Factory{FeatureRegistry: reg}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	actor, _ := f.NewActor(map[string]any{"id": uint64(actorID), "hp": 20, "maxHp": 20})
	s.Actors[actorID] = actor
	s.Reduce(reduceCtx(s), events.ApplyEffect{
		TargetID:   actorID,
		EffectType: types.EffectRaging,
		Duration:   types.DurationIndefinite,
	})
	return s
}

func TestReduceApplyEffect_DuplicateEffect_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	s.Reduce(reduceCtx(s), events.ApplyEffect{TargetID: actorID, EffectType: types.EffectBlinded})
	s.Reduce(reduceCtx(s), events.ApplyEffect{TargetID: actorID, EffectType: types.EffectBlinded})

	a, _ := s.Actor(actorID)
	if !a.HasEffect(types.EffectBlinded) {
		t.Error("expected EffectBlinded still present")
	}
}

func TestReduceApplyEffect_RegistryMissing_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	s.Reduce(reduceCtx(s), events.ApplyEffect{TargetID: actorID, EffectType: types.EffectRaging})

	a, _ := s.Actor(actorID)
	if a.HasEffect(types.EffectRaging) {
		t.Error("expected EffectRaging NOT applied when registry missing")
	}
}

func TestReduceApplyEffect_Raging(t *testing.T) {
	actorID := types.ActorID(1)
	featureSourceID := types.NewFeatureInstanceID()

	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f := Factory{FeatureRegistry: reg}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	actor, _ := f.NewActor(map[string]any{"id": uint64(actorID), "hp": 20, "maxHp": 20})
	s.Actors[actorID] = actor

	s.Reduce(reduceCtx(s), events.ApplyEffect{
		TargetID:        actorID,
		SourceActorID:   actorID,
		SourceFeatureID: featureSourceID,
		EffectType:      types.EffectRaging,
		Duration:        types.DurationIndefinite,
	})

	a, _ := s.Actor(actorID)
	if !a.HasEffect(types.EffectRaging) {
		t.Error("actor should have EffectRaging")
	}
	var hasRaging bool
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureRaging {
			hasRaging = true
			break
		}
	}
	if !hasRaging {
		t.Error("actor should have FeatureRaging spawned by EffectRaging")
	}
}

func TestReduceApplyEffect_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	s.Reduce(reduceCtx(s), events.ApplyEffect{TargetID: 99, EffectType: types.EffectBlinded})
}

func TestReduceExpireEffect(t *testing.T) {
	actorID := types.ActorID(1)
	s := newStateWithRaging(t, actorID)
	s.Reduce(reduceCtx(s), events.ExpireEffect{TargetID: actorID, EffectType: types.EffectRaging})
	a, _ := s.Actor(actorID)
	if a.HasEffect(types.EffectRaging) {
		t.Error("expected EffectRaging removed after ExpireEffect")
	}
}

func TestReduceExpireEffect_BySpawnedFeatureID(t *testing.T) {
	actorID := types.ActorID(1)
	s := newStateWithRaging(t, actorID)

	a, _ := s.Actor(actorID)
	var ragingID types.FeatureInstanceID
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureRaging {
			ragingID = feat.ID()
			break
		}
	}
	if ragingID == types.InvalidFeatureInstanceID {
		t.Fatal("expected FeatureRaging before expire")
	}

	s.Reduce(reduceCtx(s), events.ExpireEffect{TargetID: actorID, SpawnedFeatureID: ragingID})

	a, _ = s.Actor(actorID)
	if a.HasEffect(types.EffectRaging) {
		t.Error("expected EffectRaging removed")
	}
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureRaging {
			t.Error("expected FeatureRaging removed")
		}
	}
}

func TestReduceExpireEffect_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	s.Reduce(reduceCtx(s), events.ExpireEffect{TargetID: 99, EffectType: types.EffectRaging})
}

func TestReduceTickEffects_RemovesFeatureOnExpiry(t *testing.T) {
	actorID := types.ActorID(1)
	s := newStateWithRaging(t, actorID)
	s.Reduce(reduceCtx(s), events.ApplyEffect{TargetID: actorID, EffectType: types.EffectBlinded})

	s.Reduce(reduceCtx(s), events.TickEffects{ActorID: actorID})

	a, _ := s.Actor(actorID)
	if a.HasEffect(types.EffectBlinded) {
		t.Error("expected EffectBlinded removed after tick")
	}
}

func TestReduceTickEffects_ExpiresEffect(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	s.Reduce(reduceCtx(s), events.ApplyEffect{TargetID: actorID, EffectType: types.EffectBlinded})
	s.Reduce(reduceCtx(s), events.TickEffects{ActorID: actorID})

	a, _ := s.Actor(actorID)
	if a.HasEffect(types.EffectBlinded) {
		t.Error("expected EffectBlinded expired after TickEffects with Ticks=0")
	}
}

func TestReduceTickEffects_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	s.Reduce(reduceCtx(s), events.TickEffects{ActorID: 99})
}

func newStateWithConcentrating(t *testing.T, casterID types.ActorID, castID types.CastInstanceID) *State {
	t.Helper()
	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f := Factory{FeatureRegistry: reg}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	actor, _ := f.NewActor(map[string]any{"id": uint64(casterID), "hp": 20, "maxHp": 20})
	s.Actors[casterID] = actor
	s.Reduce(reduceCtx(s), events.ApplyEffect{
		TargetID:       casterID,
		EffectType:     types.EffectConcentrating,
		CastInstanceID: castID,
		Duration:       types.DurationIndefinite,
	})
	return s
}

func TestReduceApplyEffect_Concentrating(t *testing.T) {
	casterID := types.ActorID(1)
	castID := types.NewCastInstanceID()
	s := newStateWithConcentrating(t, casterID, castID)

	a, _ := s.Actor(casterID)
	if !a.HasEffect(types.EffectConcentrating) {
		t.Error("actor should have EffectConcentrating")
	}
	var hasFeature bool
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureConcentrating {
			hasFeature = true
			break
		}
	}
	if !hasFeature {
		t.Error("actor should have FeatureConcentrating spawned by EffectConcentrating")
	}
}

func TestReduceExpireEffect_Concentrating_RemovesFeature(t *testing.T) {
	casterID := types.ActorID(1)
	castID := types.NewCastInstanceID()
	s := newStateWithConcentrating(t, casterID, castID)

	derived := s.Reduce(reduceCtx(s), events.ExpireEffect{
		TargetID:       casterID,
		EffectType:     types.EffectConcentrating,
		CastInstanceID: castID,
	})

	a, _ := s.Actor(casterID)
	if a.HasEffect(types.EffectConcentrating) {
		t.Error("expected EffectConcentrating removed after expire")
	}
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureConcentrating {
			t.Error("expected FeatureConcentrating removed after expire")
			break
		}
	}

	var hasDispel bool
	for _, ev := range derived {
		if d, ok := ev.(events.DispelEffects); ok && d.CastInstanceID == castID {
			hasDispel = true
		}
	}
	if !hasDispel {
		t.Error("expected DispelEffects{CastInstanceID} in derived events after expiring EffectConcentrating")
	}
}

func TestReduceDispelEffects_Cascade(t *testing.T) {
	casterID := types.ActorID(1)
	targetID := types.ActorID(2)
	castID := types.NewCastInstanceID()

	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	fac := Factory{FeatureRegistry: reg}
	s, _ := fac.NewState(StateConfig{World: TestWorld.NewDungeon()})
	caster, _ := fac.NewActor(map[string]any{"id": uint64(casterID), "hp": 20, "maxHp": 20})
	target, _ := fac.NewActor(map[string]any{"id": uint64(targetID), "hp": 20, "maxHp": 20})
	s.Actors[casterID] = caster
	s.Actors[targetID] = target

	s.Reduce(reduceCtx(s), events.ApplyEffect{
		TargetID:       targetID,
		EffectType:     types.EffectBlinded,
		CastInstanceID: castID,
	})

	a, _ := s.Actor(targetID)
	if !a.HasEffect(types.EffectBlinded) {
		t.Fatal("expected EffectBlinded before DispelEffects")
	}

	derived := s.Reduce(reduceCtx(s), events.DispelEffects{CastInstanceID: castID})
	for _, ev := range derived {
		s.Reduce(reduceCtx(s), ev)
	}

	a, _ = s.Actor(targetID)
	if a.HasEffect(types.EffectBlinded) {
		t.Error("expected EffectBlinded removed by DispelEffects cascade")
	}
}
