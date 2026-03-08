package state_test

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/state"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

// TestReduceApplyEffect_Raging verifies that applying EffectRaging to an actor
// both records the effect and spawns the FeatureRaging behavior feature.
func TestReduceApplyEffect_Raging(t *testing.T) {
	actorID := types.ActorID(1)
	featureSourceID := types.NewFeatureInstanceID()

	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	f := state.Factory{FeatureRegistry: reg}
	s, err := f.NewState(state.StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	actor, _ := f.NewActor(state.ActorConfig{ActorID: actorID, Hp: 20, Maxhp: 20})
	s.Actors[actorID] = actor

	state.Reduce(s, events.ApplyEffect{
		TargetID:        actorID,
		SourceActorID:   actorID,
		SourceFeatureID: featureSourceID,
		EffectType:      types.EffectRaging,
	})

	a, _ := s.Actor(actorID)

	if !a.HasEffect(types.EffectRaging) {
		t.Error("actor should have EffectRaging")
	}

	var hasRaging bool
	for _, feat := range a.Features().All {
		if feat.Type() == types.FeatureRaging {
			hasRaging = true
			break
		}
	}
	if !hasRaging {
		t.Error("actor should have FeatureRaging spawned by EffectRaging")
	}
}
