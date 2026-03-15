package game

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type command int

const (
	CommandTypeJoin command = iota
	CommandTypeIntent
)

type Command interface {
	Type() command
}

type CommandIntent struct {
	ActorID types.ActorID
	Intent  intent.Intent
}

func (c CommandIntent) Type() command { return CommandTypeIntent }

type CommandJoin struct {
}

func (c CommandJoin) Type() command { return CommandTypeJoin }

type ServerEvent struct {
	Snapshot Snapshot
}
