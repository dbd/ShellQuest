package resolve

import (
	"strings"
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/controller"
	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
)

// TestReactionOptions_AgreeWithResolver checks that, for one state, every
// reaction the controller lists as available is accepted by the resolver, and
// every one listed as unavailable is rejected with the same reason. A hidden
// reaction is rejected too.
func TestReactionOptions_AgreeWithResolver(t *testing.T) {
	refused := newStubReaction("test.agree.refused")
	refused.canErr = errHook
	noSlot := newStubReaction("test.agree.spell")
	noSlot.spec.Spell = testSpellReaction
	hidden := newStubReaction("test.agree.hidden")
	hidden.spec.Trigger = types.TriggerHitByAttack
	wizard := dummies.Actor().Class(types.ClassWizard, 1).PreparedSpells(types.ClassWizard, testSpellReaction)
	s, ctx, reactorID, initiatorID := reactStateWith(t, wizard, oaReactorPos, oaInitiatorPos, refused, noSlot, hidden)
	ev := leaveReach(initiatorID)

	opts := controller.ReactionOptions(controller.TurnCtx{ActorID: reactorID, State: s}, ev)
	if len(opts) != 3 {
		t.Fatalf("want Opportunity Attack, the refused and the slotless reactions listed, got %v", opts)
	}
	for _, opt := range opts {
		_, err := ResolveReactIntent(ctx, intent.IntentReact{ReactorActorID: reactorID, FeatureInstanceID: opt.ID, Event: ev})
		switch {
		case opt.Available() && err != nil:
			t.Errorf("%s: listed available, resolver rejected it: %v", opt.Name, err)
		case !opt.Available() && (err == nil || !strings.Contains(err.Error(), opt.Unavailable)):
			t.Errorf("%s: listed unavailable (%q), resolver said %v", opt.Name, opt.Unavailable, err)
		}
	}
	if _, err := ResolveReactIntent(ctx, intent.IntentReact{ReactorActorID: reactorID, FeatureInstanceID: hidden.ID(), Event: ev}); err == nil {
		t.Error("a hidden reaction must be rejected")
	}
}

// TestActivationOptions_AgreeWithResolver checks the same for activations,
// with the Bonus Action spent so Rage is listed unavailable.
func TestActivationOptions_AgreeWithResolver(t *testing.T) {
	s, actor, ctx := activateWith(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	applyEvents(s, []events.Event{events.TurnBudgetSpent{ActorID: actor.ID(), Cost: types.CostBonusAction}})

	opts := controller.ActivationOptions(controller.TurnCtx{ActorID: actor.ID(), State: s})
	if len(opts) == 0 {
		t.Fatal("want the Barbarian's activatables listed")
	}
	for _, opt := range opts {
		_, err := ResolveActivateIntent(ctx, intent.IntentActivate{TargetActorID: actor.ID(), FeatureInstanceID: opt.ID})
		switch {
		case opt.Available() && err != nil:
			t.Errorf("%s: listed available, resolver rejected it: %v", opt.Name, err)
		case !opt.Available() && (err == nil || !strings.Contains(err.Error(), opt.Unavailable)):
			t.Errorf("%s: listed unavailable (%q), resolver said %v", opt.Name, opt.Unavailable, err)
		}
	}
}
