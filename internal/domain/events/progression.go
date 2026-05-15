package events

import "github.com/dbd/ShellQuest/internal/domain/types"

const TypeXpGained = "TypeXpGained"

type XpGained struct {
	ActorID types.ActorID
	Amount  int
}

func (XpGained) EventKind() string { return TypeXpGained }

const TypeClassLevelGained = "TypeClassLevelGained"

type ClassLevelGained struct {
	ActorID  types.ActorID
	ClassKey types.ClassKey
	HPGain   int
}

func (ClassLevelGained) EventKind() string { return TypeClassLevelGained }
