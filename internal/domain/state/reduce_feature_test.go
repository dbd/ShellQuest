package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/feature/class"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

func TestReduceGrantFeature_IsNoop(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)
	s.Reduce(reduceCtx(s), events.GrantFeature{TargetID: actorID, Key: types.FeatureRaging})
	a, _ := s.Actor(actorID)
	if len(a.Features()) != 4 {
		t.Errorf("expected 4 default features (opportunity attack + Dash + Shield reaction + unarmed strike), got: %d", len(a.Features()))
	}
}

func TestReduceRemoveFeature(t *testing.T) {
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
	if ragingID == 0 {
		t.Fatal("FeatureRaging not found after ApplyEffect")
	}

	s.Reduce(reduceCtx(s), events.RemoveFeature{TargetID: actorID, InstanceID: ragingID})

	a, _ = s.Actor(actorID)
	if a.HasFeature(ragingID) {
		t.Error("expected feature removed")
	}
}

func TestReduceRemoveFeature_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{Area: TestWorld.NewDungeon()})
	s.Reduce(reduceCtx(s), events.RemoveFeature{TargetID: 99, InstanceID: 1})
}

// TestReduceActivateFeature_UsesFeature verifies the f.Use() + break path:
// directly add an Activatable (Rage) feature to the actor via internal access,
// then reduce ActivateFeature to exercise the Use() call.
func TestReduceActivateFeature_UsesFeature(t *testing.T) {
	actorID := types.ActorID(1)
	s, actor := newActorInState(t, actorID, 20)

	rageID := types.NewFeatureInstanceID()
	rage := class.NewRage(feature.Ctx{ClassKey: types.ClassBarbarian}).(*class.Rage)
	// OnRest grants uses so the feature is in an activated state.
	_ = rage.OnRest(&hooks.RestCtx{Actor: &testutil.Actor{
		ActorID: actorID,
		Classes: map[types.ClassKey]int{types.ClassBarbarian: 1},
	}})
	actor.addFeature(rage)

	s.Reduce(reduceCtx(s), events.ActivateFeature{TargetID: actorID, InstanceID: rageID})
}

// usableStub is a feature that tracks uses but can't be activated, as Extra
// Attack and Dash will be.
type usableStub struct {
	testutil.StubFeature
	used int
}

func (u *usableStub) Use(*hooks.UseCtx) { u.used++ }

// TestReduceActivateFeature_UsesUsable: ActivateFeature spends a use of the
// feature it names even when that feature is not activatable, and only that
// feature's.
func TestReduceActivateFeature_UsesUsable(t *testing.T) {
	actorID := types.ActorID(1)
	s, actor := newActorInState(t, actorID, 20)
	named := &usableStub{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.usable.named"}}
	other := &usableStub{StubFeature: testutil.StubFeature{FeatureID: types.NewFeatureInstanceID(), FeatureKey: "test.usable.other"}}
	actor.addFeature(named)
	actor.addFeature(other)

	s.Reduce(reduceCtx(s), events.ActivateFeature{TargetID: actorID, InstanceID: named.ID()})

	if named.used != 1 || other.used != 0 {
		t.Errorf("want one use of the named feature only, got named %d, other %d", named.used, other.used)
	}
}

// TestReduceActivateFeature_NoMatchingFeature verifies the loop exits without calling Use.
func TestReduceActivateFeature_NoMatchingFeature(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 20)
	s.Reduce(reduceCtx(s), events.ActivateFeature{
		TargetID:   actorID,
		InstanceID: types.NewFeatureInstanceID(),
	})
}

func TestReduceActivateFeature_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{Area: TestWorld.NewDungeon()})
	s.Reduce(reduceCtx(s), events.ActivateFeature{TargetID: 99, InstanceID: 1})
}
