package state

import (
	"errors"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	"github.com/dbd/ShellQuest/internal/domain/rules"
	specsclass "github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
	_ "github.com/dbd/ShellQuest/internal/testutil/fixtures"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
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
	evts := s.Reduce(reduceCtx(s), events.XpGained{ActorID: actorID, Amount: 299})
	if len(evts) != 0 {
		t.Errorf("want 0 derived events, got %d", len(evts))
	}
}

func TestReduceXpGained_CrossesOneThreshold_GrantsOneLevelUp(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)
	evts := s.Reduce(reduceCtx(s), events.XpGained{ActorID: actorID, Amount: 300})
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
	evts := s.Reduce(reduceCtx(s), events.XpGained{ActorID: actorID, Amount: 2700})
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
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	evts := s.Reduce(reduceCtx(s), events.XpGained{ActorID: 99, Amount: 300})
	if len(evts) != 0 {
		t.Errorf("want 0 events for unknown actor, got %d", len(evts))
	}
}

// --- reduceClassLevelGained ---

func TestReduceClassLevelGained_IncrementsClassLevelAndMaxHP(t *testing.T) {
	actorID := types.ActorID(1)
	s, actor := newActorInState(t, actorID, 10)
	hpBefore := actor.MaxHP()

	s.Reduce(reduceCtx(s), events.ClassLevelGained{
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

	evts := s.Reduce(reduceCtx(s), events.ClassLevelGained{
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

// newRegisteredActorInState builds a state whose feature registry has every
// class, species and effect factory, and adds one actor with the given params.
func newRegisteredActorInState(t *testing.T, params map[string]any) (*State, *Actor) {
	t.Helper()
	f, err := NewFactory(nil, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}
	s, err := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	a, err := f.NewActor(params)
	if err != nil {
		t.Fatalf("NewActor: %v", err)
	}
	s.Actors[a.ID()] = a
	return s, a
}

// gainClassLevel reduces a ClassLevelGained and the events it derives.
func gainClassLevel(s *State, actorID types.ActorID, ck types.ClassKey) {
	for _, ev := range s.Reduce(reduceCtx(s), events.ClassLevelGained{ActorID: actorID, ClassKey: ck}) {
		s.Reduce(reduceCtx(s), ev)
	}
}

func TestReduceClassLevelGained_GrantedFeatureCarriesClassKey(t *testing.T) {
	actorID := types.ActorID(1)
	s, a := newRegisteredActorInState(t, map[string]any{"id": uint64(actorID), "hp": 10, "maxHp": 10})

	gainClassLevel(s, actorID, types.ClassFighter)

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

func TestReduceClassLevelGained_InitializesClassResources(t *testing.T) {
	actorID := types.ActorID(1)
	s, a := newRegisteredActorInState(t, map[string]any{"id": uint64(actorID), "hp": 10, "maxHp": 10})

	gainClassLevel(s, actorID, types.ClassFighter)

	r := a.GetResource(types.ResourceSecondWind)
	if r == nil {
		t.Fatal("ResourceSecondWind not initialized")
	}
	if r.Used != 0 {
		t.Errorf("Used: want 0, got %d", r.Used)
	}
	if want := rules.ResourceCapacity(types.ResourceSecondWind, 1); r.Uses != want {
		t.Errorf("Uses: want %d, got %d", want, r.Uses)
	}
}

func TestReduceClassLevelGained_DoesNotReplenishResources(t *testing.T) {
	actorID := types.ActorID(1)
	s, a := newRegisteredActorInState(t, map[string]any{"id": uint64(actorID), "hp": 10, "maxHp": 10})

	gainClassLevel(s, actorID, types.ClassFighter)
	a.GetResource(types.ResourceSecondWind).Used = 1
	gainClassLevel(s, actorID, types.ClassFighter)

	r := a.GetResource(types.ResourceSecondWind)
	if r.Used != 1 {
		t.Errorf("Used: want 1, got %d", r.Used)
	}
	if want := rules.ResourceCapacity(types.ResourceSecondWind, 2); r.Uses != want {
		t.Errorf("Uses: want %d, got %d", want, r.Uses)
	}
}

func TestNewActor_GrantsClassFeaturesAndResources(t *testing.T) {
	_, a := newRegisteredActorInState(t, map[string]any{
		"id": uint64(1), "hp": 10, "maxHp": 10,
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassBarbarian: {Class: types.ClassBarbarian, Level: 3},
		},
	})

	var rage interface{ ClassKey() types.ClassKey }
	for _, feat := range a.Features() {
		if feat.Type() == types.FeatureRage {
			rage = feat.(interface{ ClassKey() types.ClassKey })
		}
	}
	if rage == nil {
		t.Fatal("Rage not granted")
	}
	if rage.ClassKey() != types.ClassBarbarian {
		t.Errorf("Rage ClassKey: want %v, got %v", types.ClassBarbarian, rage.ClassKey())
	}
	r := a.GetResource(types.ResourceRage)
	if r == nil {
		t.Fatal("ResourceRage not initialized")
	}
	if want := rules.ResourceCapacity(types.ResourceRage, 3); r.Uses != want {
		t.Errorf("Rage Uses: want %d, got %d", want, r.Uses)
	}
}

// canActivateFeature returns CanActivate for the actor's feature of the given type.
func canActivateFeature(t *testing.T, a *Actor, key types.FeatureKey) error {
	t.Helper()
	for _, feat := range a.Features() {
		if feat.Type() == key {
			act, ok := feat.(hooks.Activatable)
			if !ok {
				t.Fatalf("%v is not Activatable", key)
			}
			return act.CanActivate(&hooks.ActivationCtx{Actor: a})
		}
	}
	t.Fatalf("%v not granted", key)
	return nil
}

func TestNewActor_Level2FighterCanActionSurge(t *testing.T) {
	_, a := newRegisteredActorInState(t, map[string]any{
		"id": uint64(1), "hp": 10, "maxHp": 10,
		"classes": map[types.ClassKey]types.ClassProgress{
			types.ClassFighter: {Class: types.ClassFighter, Level: 2},
		},
	})
	if err := canActivateFeature(t, a, types.FeatureActionSurge); err != nil {
		t.Errorf("CanActivate: want nil, got %v", err)
	}
}

func TestReduceClassLevelGained_FighterLevel2CanActionSurge(t *testing.T) {
	actorID := types.ActorID(1)
	s, a := newRegisteredActorInState(t, map[string]any{"id": uint64(actorID), "hp": 10, "maxHp": 10})

	gainClassLevel(s, actorID, types.ClassFighter)
	gainClassLevel(s, actorID, types.ClassFighter)

	if err := canActivateFeature(t, a, types.FeatureActionSurge); err != nil {
		t.Errorf("CanActivate: want nil, got %v", err)
	}
	if want := rules.ResourceCapacity(types.ResourceActionSurge, 2); a.GetResource(types.ResourceActionSurge).Uses != want {
		t.Errorf("Uses: want %d, got %d", want, a.GetResource(types.ResourceActionSurge).Uses)
	}
}

func TestNewActor_ClassGrantFactoryError(t *testing.T) {
	fr := feature.NewRegistry()
	factoryErr := errors.New("factory failed")
	if err := fr.RegisterFactory(testProgressionFeature, func(map[string]any, feature.Ctx) (feature.Feature, error) {
		return nil, factoryErr
	}); err != nil {
		t.Fatalf("RegisterFactory: %v", err)
	}
	f, err := NewFactory(fr, nil, nil)
	if err != nil {
		t.Fatalf("NewFactory: %v", err)
	}

	_, err = f.NewActor(map[string]any{
		"hp": 10, "maxHp": 10,
		"classes": map[types.ClassKey]types.ClassProgress{
			testProgressionClass: {Class: testProgressionClass, Level: 1},
		},
	})
	if !errors.Is(err, factoryErr) {
		t.Errorf("NewActor: want %v, got %v", factoryErr, err)
	}
}

func TestNewActor_ClassGrantMissingRegistry(t *testing.T) {
	f := &Factory{}
	_, err := f.NewActor(map[string]any{
		"hp": 10, "maxHp": 10,
		"classes": map[types.ClassKey]types.ClassProgress{
			testProgressionClass: {Class: testProgressionClass, Level: 1},
		},
	})
	if err == nil {
		t.Error("NewActor: want error when a class grant has no feature registry")
	}
}

func TestReduceClassLevelGained_UnknownActor_IsNoop(t *testing.T) {
	f := &Factory{}
	s, _ := f.NewState(StateConfig{World: TestWorld.NewDungeon()})
	evts := s.Reduce(reduceCtx(s), events.ClassLevelGained{ActorID: 99, ClassKey: testProgressionClass, HPGain: 5})
	if len(evts) != 0 {
		t.Errorf("want 0 events for unknown actor, got %d", len(evts))
	}
}

func TestReduceClassLevelGained_UnknownClass_NoGrants(t *testing.T) {
	actorID := types.ActorID(1)
	s, _ := newActorInState(t, actorID, 10)

	evts := s.Reduce(reduceCtx(s), events.ClassLevelGained{
		ActorID:  actorID,
		ClassKey: "class.not.registered",
		HPGain:   3,
	})
	if len(evts) != 0 {
		t.Errorf("want 0 grant events for unknown class, got %d", len(evts))
	}
}
