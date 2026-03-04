package resolve

import (
	"github.com/dbd/ShellQuest/internal/domain/feature"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/trace"
)

type RNG interface {
	Roll(sides int) int
}

type Ctx struct {
	RNG         RNG
	Sink        trace.Sink
	ActorLookup func(id types.ActorID) (*Actor, bool)
}

type Combatant interface {
	types.Combatant
	Features() feature.Manager
}
