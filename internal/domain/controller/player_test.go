package controller

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/testutil/dummies"
	"github.com/dbd/ShellQuest/internal/trace"
)

// newPlayer is a player controller with the given callbacks; nil ones do
// nothing.
func newPlayer(id types.ActorID, prompt func(*types.PromptCtx), actions, reaction func([]types.FeatureOption)) *PlayerController {
	if prompt == nil {
		prompt = func(*types.PromptCtx) {}
	}
	if actions == nil {
		actions = func([]types.FeatureOption) {}
	}
	if reaction == nil {
		reaction = func([]types.FeatureOption) {}
	}
	return NewPlayer(id, prompt, actions, reaction)
}

func reactCtx(emitted *[]intent.Intent, next func() intent.Intent) ControllerCtx {
	return ControllerCtx{
		Sink:       trace.NopSink{},
		Emit:       func(i intent.Intent) { *emitted = append(*emitted, i) },
		Done:       func() {},
		NextIntent: next,
	}
}

func TestPlayerController_ID(t *testing.T) {
	c := newPlayer(types.ActorID(7), nil, nil, nil)
	if c.ID() != 7 {
		t.Errorf("expected ID=7, got %d", c.ID())
	}
}

func TestPlayerController_Prompt_DelegatesToCallback(t *testing.T) {
	prompt := types.PromptCtx{
		Title:       "Lucky",
		Description: "Rolled a natural 1, reroll using the lucky feat?",
		Boolean:     true,
	}
	cTrue := newPlayer(1, func(p *types.PromptCtx) { p.Yes = true }, nil, nil)
	cTrue.Prompt(&prompt)
	if !prompt.Yes {
		t.Error("expected Yes=true from true callback")
	}

	cFalse := newPlayer(1, func(p *types.PromptCtx) { p.Yes = false }, nil, nil)
	cFalse.Prompt(&prompt)
	if prompt.Yes {
		t.Error("expected Yes=false from false callback")
	}
}

func TestPlayerController_IsPlayer(t *testing.T) {
	c := newPlayer(1, nil, nil, nil)
	if !c.IsPlayer() {
		t.Error("expected IsPlayer=true for PlayerController")
	}
}

// TestPlayerController_Act: the actor's activation options are sent before
// the action, then the player's intent is emitted.
func TestPlayerController_Act(t *testing.T) {
	sc := newOptionsScene(t, dummies.Actor().Class(types.ClassBarbarian, 1))
	var sent []types.FeatureOption
	c := newPlayer(sc.reactorID, nil, func(opts []types.FeatureOption) { sent = opts }, nil)
	end := intent.IntentEndTurn{TargetActorID: sc.reactorID}
	var emitted []intent.Intent

	if err := c.Act(reactCtx(&emitted, func() intent.Intent { return end }), sc.turn()); err != nil {
		t.Fatalf("Act: %v", err)
	}
	if _, ok := optionsByName(sent)["Rage"]; !ok {
		t.Errorf("want Rage among the activation options sent, got %v", sent)
	}
	if len(emitted) != 1 || emitted[0] != intent.Intent(end) {
		t.Errorf("want the player's intent emitted, got %v", emitted)
	}
}

// TestPlayerController_React: the player is sent the options and their choice
// is emitted only when a reaction is available. With none available, or no
// window, they aren't asked and nothing is emitted.
func TestPlayerController_React(t *testing.T) {
	cases := []struct {
		name      string
		used      bool
		event     func(*optionsScene) events.Event
		wantAsked bool
	}{
		{"available", false, func(sc *optionsScene) events.Event { return sc.leave }, true},
		{"reaction used", true, func(sc *optionsScene) events.Event { return sc.leave }, false},
		{"no window", false, func(*optionsScene) events.Event { return events.TurnEnded{} }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newOptionsScene(t, dummies.Actor())
			if tc.used {
				sc.apply(events.TurnBudgetSpent{ActorID: sc.reactorID, Cost: types.CostReaction})
			}
			var sent []types.FeatureOption
			c := newPlayer(sc.reactorID, nil, nil, func(opts []types.FeatureOption) { sent = opts })
			choice := intent.IntentReact{ReactorActorID: sc.reactorID}
			next := func() intent.Intent {
				if !tc.wantAsked {
					t.Fatal("must not wait for input")
				}
				return choice
			}
			var emitted []intent.Intent

			if err := c.React(reactCtx(&emitted, next), sc.turn(), tc.event(sc)); err != nil {
				t.Fatalf("React: %v", err)
			}
			if asked := sent != nil; asked != tc.wantAsked {
				t.Errorf("asked = %v, want %v", asked, tc.wantAsked)
			}
			if tc.wantAsked && (len(emitted) != 1 || emitted[0] != intent.Intent(choice)) {
				t.Errorf("want the player's choice emitted, got %v", emitted)
			}
			if !tc.wantAsked && len(emitted) != 0 {
				t.Errorf("want nothing emitted, got %v", emitted)
			}
		})
	}
}
