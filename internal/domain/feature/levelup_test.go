package feature

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/registry"
	specsclass "github.com/dbd/ShellQuest/internal/domain/specs/class"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	_ "github.com/dbd/ShellQuest/internal/testutil/fixtures"
)

const testLevelUpClassKey types.ClassKey = "test.feature.levelup.class"

func init() {
	registry.GlobalRegistry.Classes.MustRegister(specsclass.ClassSpec{
		Key:  testLevelUpClassKey,
		Name: "Test Class",
	})
}

func TestLevelUpAvailable_Activate_ReturnsLevelUpIntentAndDispel(t *testing.T) {
	actorID := types.ActorID(1)
	actor := testutil.NewMockActor(actorID)
	f := &LevelUpAvailable{id: types.NewFeatureInstanceID()}

	// Classes.All() is sorted by name. Pick index 0 and verify the result matches it.
	classes := registry.GlobalRegistry.Classes.All()
	if len(classes) == 0 {
		t.Fatal("no classes registered")
	}
	wantKey := classes[0].Key
	prompter := testutil.NewPrompter().WithChoice(0)

	result, err := f.Activate(&hooks.ActivationCtx{
		Actor:    actor,
		Prompter: prompter,
	})
	if err != nil {
		t.Fatalf("Activate: unexpected error: %v", err)
	}
	if len(result.LevelUpIntents) != 1 {
		t.Fatalf("want 1 LevelUpIntent, got %d", len(result.LevelUpIntents))
	}
	lu := result.LevelUpIntents[0]
	if lu.ActorID != actorID {
		t.Errorf("LevelUpIntent.ActorID: want %d, got %d", actorID, lu.ActorID)
	}
	if lu.ClassKey != wantKey {
		t.Errorf("LevelUpIntent.ClassKey: want %v, got %v", wantKey, lu.ClassKey)
	}
	if !result.Dispel {
		t.Error("want Dispel=true so feature is removed immediately after activation")
	}
}

func TestLevelUpAvailable_Use_SetsUsed(t *testing.T) {
	actorID := types.ActorID(1)
	actor := testutil.NewMockActor(actorID)
	f := &LevelUpAvailable{id: types.NewFeatureInstanceID()}

	if f.used {
		t.Fatal("expected used=false before Use()")
	}
	f.Use(&hooks.UseCtx{Actor: actor})
	if !f.used {
		t.Error("expected used=true after Use()")
	}
}

func TestLevelUpAvailable_Dispel_WhenNotUsed_ReturnsEmpty(t *testing.T) {
	f := &LevelUpAvailable{id: types.NewFeatureInstanceID()}
	res := f.Dispel(&hooks.TurnCtx{})
	if res.FeatureInstanceID != types.InvalidFeatureInstanceID {
		t.Error("expected empty DispelResult when feature has not been used")
	}
}

func TestLevelUpAvailable_Dispel_WhenUsed_ReturnsID(t *testing.T) {
	id := types.NewFeatureInstanceID()
	f := &LevelUpAvailable{
		id:   id,
		used: true,
	}
	res := f.Dispel(&hooks.TurnCtx{})
	if res.FeatureInstanceID != id {
		t.Errorf("DispelResult.FeatureInstanceID: want %d, got %d", id, res.FeatureInstanceID)
	}
	if res.Reason == "" {
		t.Error("expected non-empty Reason in DispelResult")
	}
}
