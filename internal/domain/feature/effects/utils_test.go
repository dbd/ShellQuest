package effects

import (
	"reflect"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

const incapOwner, incapOther = types.ActorID(1), types.ActorID(2)

// incapOwnerActor returns the owner with the given effects.
func incapOwnerActor(t *testing.T, effs ...types.EffectType) *testutil.Actor {
	t.Helper()
	o := testutil.NewMockActor(incapOwner)
	for _, e := range effs {
		if err := o.Effs.Add(&types.Effect{Type: e}); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	return o
}

func TestOwnerIncapacitated(t *testing.T) {
	apply := func(id types.ActorID, e types.EffectType) events.Event {
		return events.ApplyEffect{TargetID: id, EffectType: e}
	}
	type tcase struct {
		name       string
		event      events.Event
		ownerHas   []types.EffectType
		wantReason string
		wantOK     bool
	}
	cases := []tcase{
		{"owner died", events.ActorDied{ActorID: incapOwner}, nil, "died", true},
		{"other died", events.ActorDied{ActorID: incapOther}, nil, "", false},
		{"incapacitated event not applied to owner", apply(incapOwner, types.EffectIncapacitated), nil, "", false},
		{"other incapacitated", apply(incapOther, types.EffectIncapacitated), []types.EffectType{types.EffectIncapacitated}, "", false},
		{"owner gets Prone", apply(incapOwner, types.EffectProne), []types.EffectType{types.EffectProne}, "", false},
		{"unrelated event", events.TurnEnded{ActorID: incapOwner}, []types.EffectType{types.EffectIncapacitated}, "", false},
	}
	for _, e := range []types.EffectType{types.EffectIncapacitated, types.EffectParalyzed, types.EffectPetrified, types.EffectStunned, types.EffectUnconscious} {
		cases = append(cases, tcase{"owner gets " + string(e), apply(incapOwner, e), []types.EffectType{e}, "incapacitated", true})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := &hooks.EventCtx{Event: tc.event, Owner: incapOwnerActor(t, tc.ownerHas...)}

			reason, ok := ownerIncapacitated(ctx)

			if ok != tc.wantOK || reason != tc.wantReason {
				t.Errorf("ownerIncapacitated = (%q, %v), want (%q, %v)", reason, ok, tc.wantReason, tc.wantOK)
			}
		})
	}
}

func TestRaging_OnEvent_Incapacitated(t *testing.T) {
	cases := []struct {
		name       string
		event      events.Event
		wantReason string
	}{
		{"death ends rage", events.ActorDied{ActorID: incapOwner}, "died"},
		{"incapacitated ends rage", events.ApplyEffect{TargetID: incapOwner, EffectType: types.EffectIncapacitated}, "incapacitated"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRaging()

			got := r.OnEvent(&hooks.EventCtx{Event: tc.event, Owner: incapOwnerActor(t, types.EffectIncapacitated)})

			want := []events.Event{events.ExpireEffect{
				TargetID:         incapOwner,
				SpawnedFeatureID: r.ID(),
				Reason:           tc.wantReason,
			}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("events = %v, want %v", got, want)
			}
		})
	}
}

func TestConcentrating_OnEvent(t *testing.T) {
	castID := types.NewCastInstanceID()
	cases := []struct {
		name       string
		event      events.Event
		wantReason string
	}{
		{"death ends concentration", events.ActorDied{ActorID: incapOwner}, "died"},
		{"incapacitated ends concentration", events.ApplyEffect{TargetID: incapOwner, EffectType: types.EffectIncapacitated}, "incapacitated"},
		{"other actor's death ignored", events.ActorDied{ActorID: incapOther}, ""},
		{"unrelated event ignored", events.TurnStarted{ActorID: incapOwner}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := NewConcentrating(feature.Ctx{CastInstanceID: castID}).(*Concentrating)

			got := f.OnEvent(&hooks.EventCtx{Event: tc.event, Owner: incapOwnerActor(t, types.EffectIncapacitated)})

			if tc.wantReason == "" {
				if len(got) != 0 {
					t.Errorf("events = %v, want none", got)
				}
				return
			}
			want := []events.Event{events.ExpireEffect{
				TargetID:       incapOwner,
				EffectType:     types.EffectConcentrating,
				CastInstanceID: castID,
				Reason:         tc.wantReason,
			}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("events = %v, want %v", got, want)
			}
		})
	}
}
