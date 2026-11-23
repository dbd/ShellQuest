package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	specsclass "github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

const testProgressionClass types.ClassKey = "test.state.progression.class"
const testProgressionFeature types.FeatureKey = "test.state.progression.feature"

func init() {
	registry.GlobalRegistry.Classes.MustRegister(specsclass.ClassSpec{
		Key:  testProgressionClass,
		Name: "Test Progression Class",
		Progression: []specsclass.LevelGrant{
			{
				Level:         1,
				GrantFeatures: []types.FeatureKey{testProgressionFeature},
			},
		},
	})
}

// --- reduceXpGained ---

func TestReduceXpGained_BelowThreshold_NoEvents(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)
	evts := Reduce(s, events.XpGained{ActorID: actorID, Amount: 299})
	if len(evts) != 0 {
		t.Errorf("want 0 derived events, got %d", len(evts))
	}
}

func TestReduceXpGained_CrossesOneThreshold_GrantsOneLevelUp(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)
	evts := Reduce(s, events.XpGained{ActorID: actorID, Amount: 300})
	if len(evts) != 1 {
		t.Fatalf("want 1 GrantFeature event, got %d", len(evts))
	}
	gf, ok := evts[0].(events.GrantFeature)
	if !ok {
		t.Fatalf("evts[0]: want GrantFeature, got %T", evts[0])
	}
	if gf.TargetID != actorID {
		t.Errorf("GrantFeature.TargetID: want %d, got %d", actorID, gf.TargetID)
	}
	if gf.Key != types.FeatureLevelUpAvailable {
		t.Errorf("GrantFeature.Key: want %v, got %v", types.FeatureLevelUpAvailable, gf.Key)
	}
}

func TestReduceXpGained_CrossesMultipleThresholds_GrantsMultipleLevelUps(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)
	// 0 XP → level 1; gaining 2700 XP crosses levels 2, 3, and 4 → 3 level ups
	evts := Reduce(s, events.XpGained{ActorID: actorID, Amount: 2700})
	if len(evts) != 3 {
		t.Fatalf("want 3 GrantFeature events, got %d", len(evts))
	}
	for i, e := range evts {
		if _, ok := e.(events.GrantFeature); !ok {
			t.Errorf("evts[%d]: want GrantFeature, got %T", i, e)
		}
	}
}

func TestReduceXpGained_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{})
	evts := Reduce(s, events.XpGained{ActorID: 99, Amount: 300})
	if len(evts) != 0 {
		t.Errorf("want 0 events for unknown actor, got %d", len(evts))
	}
}

// --- reduceClassLevelGained ---

func TestReduceClassLevelGained_IncrementsClassLevelAndMaxHP(t *testing.T) {
	actorID := types.ActorID(1)
	s, actor := newActorInState(t, actorID, 10)
	hpBefore := actor.MaxHP()

	Reduce(s, events.ClassLevelGained{
		ActorID:  actorID,
		ClassKey: testProgressionClass,
		HPGain:   5,
	})

	a, _ := s.Actor(actorID)
	if a.ClassLevel(testProgressionClass) != 1 {
		t.Errorf("ClassLevel: want 1, got %d", a.ClassLevel(testProgressionClass))
	}
	if a.MaxHP() != hpBefore+5 {
		t.Errorf("MaxHP: want %d, got %d", hpBefore+5, a.MaxHP())
	}
}

func TestReduceClassLevelGained_FansOutGrantFeatures(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	evts := Reduce(s, events.ClassLevelGained{
		ActorID:  actorID,
		ClassKey: testProgressionClass,
		HPGain:   0,
	})

	if len(evts) != 1 {
		t.Fatalf("want 1 GrantFeature event from level 1 progression, got %d", len(evts))
	}
	gf, ok := evts[0].(events.GrantFeature)
	if !ok {
		t.Fatalf("evts[0]: want GrantFeature, got %T", evts[0])
	}
	if gf.Key != testProgressionFeature {
		t.Errorf("GrantFeature.Key: want %v, got %v", testProgressionFeature, gf.Key)
	}
}

func TestReduceClassLevelGained_GrantedFeatureCarriesClassKey(t *testing.T) {
	f, err := NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := f.NewState(StateConfig{})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	actorID := types.ActorID(1)
	a, err := f.NewActor(map[string]any{"id": uint64(actorID), "hp": 10, "maxHp": 10})
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	s.Actors[actorID] = a

	for _, ev := range Reduce(s, events.ClassLevelGained{ActorID: actorID, ClassKey: types.ClassFighter}) {
		Reduce(s, ev)
	}

	var sw interface{ ClassKey() types.ClassKey }
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureSecondWind {
			sw = feat.(interface{ ClassKey() types.ClassKey })
		}
	}
	if sw == nil {
		t.Fatal("Second Wind not granted")
	}
	if sw.ClassKey() != types.ClassFighter {
		t.Errorf("ClassKey: want %v, got %v", types.ClassFighter, sw.ClassKey())
	}
	if a.ClassLevel(sw.ClassKey()) == 0 {
		t.Error("ClassLevel(ClassKey()): want > 0, got 0")
	}
}

func TestReduceClassLevelGained_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{})
	evts := Reduce(s, events.ClassLevelGained{ActorID: 99, ClassKey: testProgressionClass, HPGain: 5})
	if len(evts) != 0 {
		t.Errorf("want 0 events for unknown actor, got %d", len(evts))
	}
}

func TestReduceClassLevelGained_UnknownClass_NoGrants(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	evts := Reduce(s, events.ClassLevelGained{
		ActorID:  actorID,
		ClassKey: "class.not.registered",
		HPGain:   3,
	})
	if len(evts) != 0 {
		t.Errorf("want 0 grant events for unknown class, got %d", len(evts))
	}
}
