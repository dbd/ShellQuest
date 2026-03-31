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
)

type event int

const (
	EventTypeSnapshot event = iota
	EventTypeReaction
	EventTypeReroll
	EventTypeModifyRoll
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

type CommandJoin struct {
}

func (c CommandJoin) Type() command { return CommandTypeJoin }

type ServerEvent interface {
	Type() event
}

type EventSnapshot struct {
	Snapshot Snapshot
}

func (e EventSnapshot) Type() event { return EventTypeSnapshot }

type ReactionOption struct {
	FeatureInstanceID types.FeatureInstanceID
	Name              string
	Desc              string
}

// Indirectly providing functions for the UI by implementing
// the bubbletea list.Item interface
func (r ReactionOption) Title() string       { return r.Name }
func (r ReactionOption) Description() string { return r.Desc }
func (r ReactionOption) FilterValue() string { return r.Name }

type EventReaction struct {
	EventSnapshot
	ReactionOptions []ReactionOption
	Trigger         types.ReactionTrigger
}

func (e EventReaction) Type() event { return EventTypeReaction }

type EventReroll struct {
	EventSnapshot
	Trigger string
}

func (e EventReroll) Type() event { return EventTypeReroll }

type EventModifyRoll struct {
	EventSnapshot
	Trigger string
}

func (e EventModifyRoll) Type() event { return EventTypeModifyRoll }
