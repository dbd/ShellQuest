package controller

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/events"
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

// PlayerController reads its actor's choices from the client, through the
// callbacks that reach it.
type PlayerController struct {
	actorID  types.ActorID
	prompt   func(*types.PromptCtx)
	actions  func([]types.ControllerOption)
	reaction func([]types.ControllerOption)
}

// NewPlayer creates the controller for player actor id. prompt asks the
// player and fills in the answer; actions sends the actor's options before
// each action; reaction sends the reaction options when a window opens with at
// least one available. None may be nil.
func NewPlayer(id types.ActorID, prompt func(*types.PromptCtx), actions, reaction func([]types.ControllerOption)) *PlayerController {
	return &PlayerController{actorID: id, prompt: prompt, actions: actions, reaction: reaction}
}

func (c PlayerController) ID() types.ActorID              { return c.actorID }
func (c PlayerController) Prompt(prompt *types.PromptCtx) { c.prompt(prompt) }
func (c PlayerController) IsPlayer() bool                 { return true }

// Act sends the actor's options, then reads the player's choice and builds
// the intent from the server's own copy of the option chosen. A choice whose
// option is not in the list sent, or differs from it, is not emitted.
func (c PlayerController) Act(ctx ControllerCtx, turn TurnCtx) error {
	opts := Options(turn)
	c.actions(opts)
	i, err := c.fromChoice(ctx.NextChoice(), opts)
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("choice dropped", err))
	} else {
		ctx.Emit(i)
	}
	ctx.Done()
	return nil
}

// fromChoice builds the intent for ch from the copy in opts of the option it
// names, and the targets, position and slot level the player picked.
func (c PlayerController) fromChoice(ch types.Choice, opts []types.ControllerOption) (intent.Intent, error) {
	o, err := optionFor(opts, ch.Option)
	if err != nil {
		return nil, err
	}
	switch o.Kind {
	case types.OptionMove:
		return intent.IntentMove{TargetActorID: c.actorID, TargetPos: ch.Pos}, nil
	case types.OptionAttack:
		if len(ch.Targets) == 0 {
			return nil, fmt.Errorf("attack has no target")
		}
		return intent.IntentAttack{AttackerID: c.actorID, DefenderID: ch.Targets[0], Cost: o.Cost}, nil
	case types.OptionCast:
		return intent.IntentCast{
			CasterID:  c.actorID,
			TargetIDs: ch.Targets,
			Pos:       ch.Pos,
			SlotLevel: ch.Level,
			SpellKey:  o.Spell,
			ClassKey:  o.Class,
			Cost:      o.Cost,
		}, nil
	case types.OptionActivate:
		return intent.IntentActivate{TargetActorID: c.actorID, FeatureInstanceID: o.FeatureID}, nil
	case types.OptionEndTurn:
		return intent.IntentEndTurn{TargetActorID: c.actorID}, nil
	case types.OptionEquip:
		return intent.IntentEquip{TargetActorID: c.actorID, ItemInstanceID: o.Item}, nil
	case types.OptionUnequip:
		return intent.IntentUnequip{TargetActorID: c.actorID, ItemInstanceID: o.Item}, nil
	}
	return nil, fmt.Errorf("option %d has no kind", o.ID)
}

// optionFor returns the copy in opts of sent, which must be equal to it.
func optionFor(opts []types.ControllerOption, sent types.ControllerOption) (types.ControllerOption, error) {
	for _, o := range opts {
		if o.ID != sent.ID {
			continue
		}
		if o != sent {
			return types.ControllerOption{}, fmt.Errorf("option %d is not the option sent", sent.ID)
		}
		return o, nil
	}
	return types.ControllerOption{}, fmt.Errorf("no option %d", sent.ID)
}

// React asks the player only when a reaction to ev is available. The list
// sent includes the unavailable reactions, with their reasons. The player's
// choice is built into the reaction from the server's own copy of the option,
// with the slot level picked; a choice with no option declines, and one whose
// option is not in the list sent, or differs from it, is not emitted.
func (c PlayerController) React(ctx ControllerCtx, turn TurnCtx, ev events.Event) error {
	defer ctx.Done()
	opts := ReactionOptions(turn, ev)
	if _, ok := FirstAvailable(opts); !ok {
		return nil
	}
	c.reaction(opts)
	ch := ctx.NextChoice()
	if ch.Option.ID == 0 {
		return nil
	}
	o, err := optionFor(opts, ch.Option)
	if err == nil && o.Kind != types.OptionReact {
		err = fmt.Errorf("option %d is not a reaction", o.ID)
	}
	if err != nil {
		ctx.Sink.Emit(trace.ErrorEvent("reaction choice dropped", err))
		return nil
	}
	ctx.Emit(intent.IntentReact{
		ReactorActorID:    c.actorID,
		FeatureInstanceID: o.FeatureID,
		SpellKey:          o.Spell,
		ClassKey:          o.Class,
		SlotLevel:         ch.Level,
	})
	return nil
}
