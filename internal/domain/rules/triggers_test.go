package rules

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/hooks"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil"
)

func TestTriggered_LeavesReach(t *testing.T) {
	reactorPos := types.Pos{X: 0, Y: 0}
	adjacent := types.Pos{X: 1, Y: 0}
	far := types.Pos{X: 5, Y: 0}
	disengaged := testutil.NewMockActor(2)
	if err := disengaged.Effs.Add(&types.Effect{Type: types.EffectDisengaged}); err != nil {
		t.Fatalf("setup: %v", err)
	}

	cases := []struct {
		name      string
		ev        events.Event
		initiator hooks.ReactionActor
		from, to  types.Pos
		want      bool
	}{
		{"moves out of reach", events.Move{}, testutil.NewMockActor(2), adjacent, far, true},
		{"starts out of reach", events.Move{}, testutil.NewMockActor(2), far, adjacent, false},
		// Diagonal: still within reach after the move.
		{"stays in reach", events.Move{}, testutil.NewMockActor(2), adjacent, types.Pos{X: 0, Y: 1}, false},
		{"mover is disengaged", events.Move{}, disengaged, adjacent, far, false},
		{"not a move", events.Attack{}, testutil.NewMockActor(2), adjacent, far, false},
		{"no mover", events.Move{}, nil, adjacent, far, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rctx := &hooks.ReactionCtx{
				Event:            tc.ev,
				ReactorActorID:   1,
				InitiatorActorID: 2,
				Initiator:        tc.initiator,
				ReactorPos:       reactorPos,
				InitiatorFromPos: tc.from,
				InitiatorPos:     tc.to,
			}
			if got := Triggered(types.TriggerLeavesReach, rctx); got != tc.want {
				t.Errorf("Triggered = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTriggered_TargetedTriggers(t *testing.T) {
	cases := []struct {
		name    string
		trigger types.ReactionTrigger
		ev      events.Event
		want    bool
	}{
		{"hit", types.TriggerHitByAttack, events.Attack{AttackerID: 2, DefenderID: 1, Roll: types.RollOutcome{Success: true}}, true},
		{"missed", types.TriggerHitByAttack, events.Attack{AttackerID: 2, DefenderID: 1}, false},
		{"someone else attacked", types.TriggerHitByAttack, events.Attack{AttackerID: 2, DefenderID: 3, Roll: types.RollOutcome{Success: true}}, false},
		{"damaged", types.TriggerTookDamage, events.DealDamage{AttackerID: 2, DefenderID: 1}, true},
		{"someone else damaged", types.TriggerTookDamage, events.DealDamage{AttackerID: 2, DefenderID: 3}, false},
		{"damage is not an attack", types.TriggerHitByAttack, events.DealDamage{AttackerID: 2, DefenderID: 1}, false},
		{"unknown trigger", types.ReactionTrigger("test.unknown"), events.Attack{AttackerID: 2, DefenderID: 1}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rctx := &hooks.ReactionCtx{Event: tc.ev, ReactorActorID: 1, InitiatorActorID: 2}
			if a, ok := tc.ev.(events.Attack); ok {
				rctx.Roll = a.Roll
			}
			if got := Triggered(tc.trigger, rctx); got != tc.want {
				t.Errorf("Triggered = %v, want %v", got, tc.want)
			}
		})
	}
}
