package state

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	featureeffects "github.com/dbd/ShellQuest/internal/domain/feature/effects"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/roll"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
	TestWorld "github.com/dbd/ShellQuest/internal/testutil/world"
)

// applyAll reduces evs and every follow-up, follow-ups first, as game.Apply does.
func applyAll(s *State, evs ...events.Event) {
	queue := append([]events.Event{}, evs...)
	for len(queue) > 0 {
		ev := queue[0]
		queue = append(s.Reduce(reduceCtx(s), ev), queue[1:]...)
	}
}

// newConcentrationScene: the caster concentrates on cast X, which left the
// target Prone. Both also have Blinded from no cast.
func newConcentrationScene(t *testing.T) (s *State, caster, target *Actor) {
	t.Helper()
	const casterID, targetID = types.ActorID(1), types.ActorID(2)
	reg := feature.NewRegistry()
	if err := featureeffects.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	fac := Factory{FeatureRegistry: reg}
	s, err := fac.NewState(StateConfig{World: TestWorld.NewDungeon()})
	if err != nil {
		t.Fatalf("NewState: %v", err)
	}
	for _, id := range []types.ActorID{casterID, targetID} {
		a, err := fac.NewActor(map[string]any{"id": uint64(id), "hp": 20, "maxHp": 20})
		if err != nil {
			t.Fatalf("NewActor: %v", err)
		}
		s.Actors[id] = a
	}
	castID := types.NewCastInstanceID()
	applyAll(s,
		events.ApplyEffect{TargetID: casterID, EffectType: types.EffectConcentrating, CastInstanceID: castID, Duration: types.DurationIndefinite},
		events.ApplyEffect{TargetID: targetID, EffectType: types.EffectProne, CastInstanceID: castID, Duration: types.DurationIndefinite},
		events.ApplyEffect{TargetID: casterID, EffectType: types.EffectBlinded, Duration: types.DurationIndefinite},
		events.ApplyEffect{TargetID: targetID, EffectType: types.EffectBlinded, Duration: types.DurationIndefinite},
	)
	caster, target = s.Actors[casterID], s.Actors[targetID]
	if !caster.HasEffect(types.EffectConcentrating) || !target.HasEffect(types.EffectProne) {
		t.Fatal("scene not set up: caster must concentrate and target be Prone")
	}
	return s, caster, target
}

func concentratingFeature(t *testing.T, a *Actor) *featureeffects.Concentrating {
	t.Helper()
	for _, f := range a.Features() {
		if c, ok := f.(*featureeffects.Concentrating); ok {
			return c
		}
	}
	t.Fatal("caster has no Concentrating feature")
	return nil
}

// TestConcentrationEnds: death, Incapacitated and a failed concentration save
// each end the caster's concentration and the effects of that cast, and leave
// effects from no cast alone.
func TestConcentrationEnds(t *testing.T) {
	cases := []struct {
		name  string
		event func(t *testing.T, caster *Actor) events.Event
	}{
		{"caster dies", func(_ *testing.T, c *Actor) events.Event {
			return events.ActorDied{ActorID: c.ID()}
		}},
		{"caster incapacitated", func(_ *testing.T, c *Actor) events.Event {
			return events.ApplyEffect{TargetID: c.ID(), EffectType: types.EffectIncapacitated, Duration: types.DurationIndefinite}
		}},
		{"caster stunned", func(_ *testing.T, c *Actor) events.Event {
			return events.ApplyEffect{TargetID: c.ID(), EffectType: types.EffectStunned, Duration: types.DurationIndefinite}
		}},
		{"caster fails the concentration save", func(t *testing.T, c *Actor) events.Event {
			cc := &hooks.ConcentrationCheckCtx{
				ActualDamage: 20,
				Roll:         roll.NewContext(types.RollTypeConcentrationCheck, testutil.FixedRNGVal{Val: 1}),
				Actor:        c,
			}
			concentratingFeature(t, c).ConcentrationCheck(cc)
			if !cc.Failed {
				t.Fatal("concentration save should fail on a 1")
			}
			// As the resolver emits it after a failed save.
			return events.ExpireEffect{TargetID: c.ID(), EffectType: types.EffectConcentrating, CastInstanceID: cc.CastInstanceID}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, caster, target := newConcentrationScene(t)

			applyAll(s, tc.event(t, caster))

			if caster.HasEffect(types.EffectConcentrating) {
				t.Error("caster still concentrating")
			}
			for _, f := range caster.Features() {
				if f.Type() == types.FeatureConcentrating {
					t.Error("Concentrating feature not removed")
				}
			}
			if target.HasEffect(types.EffectProne) {
				t.Error("target still Prone from the concentration cast")
			}
			if !caster.HasEffect(types.EffectBlinded) || !target.HasEffect(types.EffectBlinded) {
				t.Error("an effect from no cast was removed")
			}
		})
	}
}

// TestReduceDispelEffects_NoCastIsNoop: cast ID 0 marks effects that came from
// no spell, so dispelling it must not touch them.
func TestReduceDispelEffects_NoCastIsNoop(t *testing.T) {
	s, caster, target := newConcentrationScene(t)

	if got := s.Reduce(reduceCtx(s), events.DispelEffects{CastInstanceID: types.InvalidCastInstanceID}); len(got) != 0 {
		t.Errorf("follow-ups = %v, want none", got)
	}
	if !caster.HasEffect(types.EffectBlinded) || !target.HasEffect(types.EffectBlinded) || !target.HasEffect(types.EffectProne) {
		t.Error("DispelEffects with no cast ID removed an effect")
	}
}
