package effects

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func newConcentratingActor(con int) *testutil.Actor {
	return &testutil.Actor{BaseStats: types.Stats{Con: con}}
}

func newConcentratingRollCtx(val int) *roll.Context {
	return roll.NewContext(types.RollTypeConcentrationCheck, testutil.FixedRNGVal{Val: val})
}

func TestConcentrating_BasicAccessors(t *testing.T) {
	f := NewConcentrating(feature.Ctx{}).(*Concentrating)
	if f.Type() != types.FeatureConcentrating {
		t.Errorf("type: expected FeatureConcentrating, got %v", f.Type())
	}
	if f.ID() == 0 {
		t.Error("ID: expected non-zero")
	}
	if f.Name() != "Concentrating" {
		t.Errorf("name: expected Concentrating, got %q", f.Name())
	}
}

func TestConcentrating_SavePass(t *testing.T) {
	f := NewConcentrating(feature.Ctx{}).(*Concentrating)
	ctx := &hooks.ConcentrationCheckCtx{
		ActualDamage: 20, // DC = max(10, 10) = 10
		Roll:         newConcentratingRollCtx(15),
		Actor:        newConcentratingActor(10), // CON 10 → modifier 0; 15+0=15 >= 10
	}
	f.ConcentrationCheck(ctx)
	if ctx.Failed {
		t.Error("save should pass with roll 15 vs DC 10")
	}
}

func TestConcentrating_SaveFail(t *testing.T) {
	reg := feature.NewRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	castID := types.NewCastInstanceID()
	feat, err := reg.NewWithParams(types.FeatureConcentrating, map[string]any{"castInstanceID": uint64(castID)}, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	f := feat.(*Concentrating)

	ctx := &hooks.ConcentrationCheckCtx{
		ActualDamage: 20, // DC = 10
		Roll:         newConcentratingRollCtx(1),
		Actor:        newConcentratingActor(10), // CON 10 → modifier 0; 1+0=1 < 10
	}
	f.ConcentrationCheck(ctx)
	if !ctx.Failed {
		t.Error("save should fail with roll 1 vs DC 10")
	}
	if ctx.CastInstanceID != castID {
		t.Errorf("CastInstanceID: want %v, got %v", castID, ctx.CastInstanceID)
	}
}

func TestConcentrating_DC_MinIsTen(t *testing.T) {
	f := NewConcentrating(feature.Ctx{}).(*Concentrating)
	ctx := &hooks.ConcentrationCheckCtx{
		ActualDamage: 0,
		Roll:         newConcentratingRollCtx(20),
		Actor:        newConcentratingActor(10),
	}
	f.ConcentrationCheck(ctx)
	if ctx.Roll.DC != 10 {
		t.Errorf("DC: want 10 for 0 damage, got %d", ctx.Roll.DC)
	}
}

func TestConcentrating_DC_MaxIsThirty(t *testing.T) {
	f := NewConcentrating(feature.Ctx{}).(*Concentrating)
	ctx := &hooks.ConcentrationCheckCtx{
		ActualDamage: 100,
		Roll:         newConcentratingRollCtx(20),
		Actor:        newConcentratingActor(10),
	}
	f.ConcentrationCheck(ctx)
	if ctx.Roll.DC != 30 {
		t.Errorf("DC: want 30 for 100 damage, got %d", ctx.Roll.DC)
	}
}

func TestConcentrating_ToParams_RoundTrip(t *testing.T) {
	reg := feature.NewRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	castID := types.NewCastInstanceID()
	feat, err := reg.NewWithParams(types.FeatureConcentrating, map[string]any{"castInstanceID": uint64(castID)}, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}

	flat := types.FlattenParams(feat.ToParams())
	feat2, err := reg.NewWithParams(types.FeatureConcentrating, flat, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams (round-trip): %v", err)
	}
	f2 := feat2.(*Concentrating)
	if f2.castInstanceID != castID {
		t.Errorf("castInstanceID round-trip: want %v, got %v", castID, f2.castInstanceID)
	}
}

// TestConcentrating_CastInstanceIDFromCtx: the feature takes its cast ID from
// the spawning context, so it matches its effect without FeatureParams. Saved
// params still win, and a save keeps the context's ID.
func TestConcentrating_CastInstanceIDFromCtx(t *testing.T) {
	reg := feature.NewRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ctxID, savedID := types.NewCastInstanceID(), types.NewCastInstanceID()
	cases := []struct {
		name   string
		params map[string]any
		want   types.CastInstanceID
	}{
		{"nil params", nil, ctxID},
		{"params without cast ID", map[string]any{}, ctxID},
		{"saved cast ID wins", map[string]any{"castInstanceID": uint64(savedID)}, savedID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			feat, err := reg.NewWithParams(types.FeatureConcentrating, tc.params, feature.Ctx{CastInstanceID: ctxID})
			if err != nil {
				t.Fatalf("NewWithParams: %v", err)
			}
			if got := feat.(*Concentrating).castInstanceID; got != tc.want {
				t.Errorf("castInstanceID = %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("save keeps the context's cast ID", func(t *testing.T) {
		feat, err := reg.NewWithParams(types.FeatureConcentrating, nil, feature.Ctx{CastInstanceID: ctxID})
		if err != nil {
			t.Fatalf("NewWithParams: %v", err)
		}
		loaded, err := reg.NewWithParams(types.FeatureConcentrating, types.FlattenParams(feat.ToParams()), feature.Ctx{})
		if err != nil {
			t.Fatalf("NewWithParams (load): %v", err)
		}
		if got := loaded.(*Concentrating).castInstanceID; got != ctxID {
			t.Errorf("castInstanceID after load = %v, want %v", got, ctxID)
		}
	})
}

func TestConcentrating_RegisterAll(t *testing.T) {
	reg := feature.NewRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	f, err := reg.NewWithParams(types.FeatureConcentrating, nil, feature.Ctx{})
	if err != nil {
		t.Fatalf("NewWithParams: %v", err)
	}
	if f.Type() != types.FeatureConcentrating {
		t.Errorf("expected FeatureConcentrating, got %v", f.Type())
	}
}
