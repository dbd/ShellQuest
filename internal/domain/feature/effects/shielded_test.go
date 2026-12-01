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

func TestShielded_ModifyAC_AddsFive(t *testing.T) {
	s := NewShielded(feature.Ctx{})
	actx := hooks.ArmorClassCtx{Bonus: 1}
	if err := s.(hooks.ModifyAC).ModifyAC(&actx); err != nil {
		t.Fatalf("ModifyAC: %v", err)
	}
	if actx.Bonus != 6 {
		t.Errorf("want Bonus 6, got %d", actx.Bonus)
	}
}

// TestShielded_OnEvent_ExpiresOnOwnersTurn: Shield ends when its owner's turn
// starts, and on nothing else.
func TestShielded_OnEvent_ExpiresOnOwnersTurn(t *testing.T) {
	owner, other := types.ActorID(1), types.ActorID(2)
	s := NewShielded(feature.Ctx{}).(*Shielded)
	cases := []struct {
		name  string
		event events.Event
		want  []events.Event
	}{
		{"own turn starts", events.TurnStarted{ActorID: owner}, []events.Event{events.ExpireEffect{
			TargetID:         owner,
			SpawnedFeatureID: s.ID(),
			Reason:           "Shield ends at the start of its caster's turn",
		}}},
		{"other turn starts", events.TurnStarted{ActorID: other}, nil},
		{"own turn ends", events.TurnEnded{ActorID: owner}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := s.OnEvent(&hooks.EventCtx{Event: tc.event, Owner: &testutil.Actor{ActorID: owner}})
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("want %v, got %v", tc.want, got)
			}
		})
	}
}
