package game

import (
	"github.com/dbd/ShellQuest/internal/domain/intent"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

type Command struct {
	ActorID types.ActorID
	Intent  intent.Intent
}

type ServerEvent struct {
	Snapshot Snapshot
}
