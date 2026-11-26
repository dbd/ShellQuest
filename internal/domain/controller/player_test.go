package controller

import (
	"testing"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

func TestPlayerController_ID(t *testing.T) {
	c := NewPlayer(types.ActorID(7), nil)
	if c.ID() != 7 {
		t.Errorf("expected ID=7, got %d", c.ID())
	}
}

func TestPlayerController_Reroll_DelegatesToCallback(t *testing.T) {
	prompt := types.PromptCtx{
		Title:       "Lucky",
		Description: "Rolled a natural 1, reroll using the lucky feat?",
		Boolean:     true,
	}
	cTrue := NewPlayer(1, func(p *types.PromptCtx) { p.Yes = true })
	cTrue.Prompt(&prompt)
	if !prompt.Yes {
		t.Error("expected Yes=true from true callback")
	}

	cFalse := NewPlayer(1, func(p *types.PromptCtx) { p.Yes = false })
	cFalse.Prompt(&prompt)
	if prompt.Yes {
		t.Error("expected Yes=false from false callback")
	}
}

func TestPlayerController_Reroll_NilCallback(t *testing.T) {
	c := NewPlayer(1, nil)
	prompt := types.PromptCtx{
		Title:       "Lucky",
		Description: "Rolled a natural 1, reroll using the lucky feat?",
		Boolean:     true,
	}
	c.Prompt(&prompt)
	if prompt.Yes {
		t.Error("expected Yes=false when callback is nil")
	}
}

func TestPlayerController_IsPlayer(t *testing.T) {
	c := NewPlayer(1, nil)
	if !c.IsPlayer() {
		t.Error("expected IsPlayer=true for PlayerController")
	}
}

func TestPlayerController_Act_EmitsSingleIntent(t *testing.T) {
	c := NewPlayer(1, nil)
	move := intent.IntentMove{TargetActorID: 1}
	var emitted []intent.Intent
	doneCalled := false
	ctx := ControllerCtx{
		Sink:       trace.NopSink{},
		Emit:       func(i intent.Intent) { emitted = append(emitted, i) },
		Done:       func() { doneCalled = true },
		NextIntent: func() intent.Intent { return move },
	}
	if err := c.Act(ctx, TurnCtx{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emitted) != 1 {
		t.Fatalf("expected 1 emitted intent, got %d", len(emitted))
	}
	if emitted[0] != move {
		t.Errorf("expected emitted intent to be move")
	}
	if !doneCalled {
		t.Error("expected Done to be called")
	}
}

// TestPlayerController_React_NoWindow verifies an event with no window for
// the actor returns at once, without waiting for input.
func TestPlayerController_React_NoWindow(t *testing.T) {
	c := NewPlayer(1, nil)
	var emitted []intent.Intent
	doneCalled := false
	ctx := ControllerCtx{
		Sink:       trace.NopSink{},
		Emit:       func(i intent.Intent) { emitted = append(emitted, i) },
		Done:       func() { doneCalled = true },
		NextIntent: func() intent.Intent { t.Fatal("must not wait for input"); return nil },
	}
	if err := c.React(ctx, TurnCtx{}, events.TurnEnded{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emitted) != 0 {
		t.Errorf("expected no intent, got %v", emitted)
	}
	if !doneCalled {
		t.Error("expected Done to be called")
	}
}
