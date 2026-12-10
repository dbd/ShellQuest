package game

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type command int

const (
	CommandTypeJoin command = iota
	CommandTypeIntent
	CommandTypeSave
	CommandTypePromptResponse
	CommandTypeChoice
)

type event int

const (
	EventTypeSnapshot event = iota
	EventTypeReaction
	EventTypePrompt
	EventTypeModifyRoll
	EventTypeActions
)

type Command interface {
	Type() command
}

type CommandSave struct {
	Path string
}

func (c CommandSave) Type() command { return CommandTypeSave }

type CommandIntent struct {
	ActorID types.ActorID
	Intent  intent.Intent
}

func (c CommandIntent) Type() command { return CommandTypeIntent }

// CommandChoice is ActorID's choice for its turn: an option the server sent,
// with what the player picked for it.
type CommandChoice struct {
	ActorID types.ActorID
	Choice  types.Choice
}

func (c CommandChoice) Type() command { return CommandTypeChoice }

type CommandJoin struct {
}

func (c CommandJoin) Type() command { return CommandTypeJoin }

type CommandPromptResponse struct {
	Prompt types.PromptCtx
}

func (c CommandPromptResponse) Type() command { return CommandTypePromptResponse }

type ServerEvent interface {
	Type() event
}

type EventSnapshot struct {
	Snapshot Snapshot
}

func (e EventSnapshot) Type() event { return EventTypeSnapshot }

// EventReaction asks ActorID to choose a reaction. It replaces any reaction
// prompt still pending. Unavailable options are listed with their reason.
type EventReaction struct {
	EventSnapshot
	ActorID         types.ActorID
	ReactionOptions []types.ControllerOption
}

func (e EventReaction) Type() event { return EventTypeReaction }

// EventActions carries ActorID's options, sent before each of its actions. It
// replaces the options the client holds for that actor.
type EventActions struct {
	ActorID types.ActorID
	Options []types.ControllerOption
}

func (e EventActions) Type() event { return EventTypeActions }

type EventPrompt struct {
	EventSnapshot
	Prompt  types.PromptCtx
	ActorID types.ActorID
}

func (e EventPrompt) Type() event { return EventTypePrompt }
