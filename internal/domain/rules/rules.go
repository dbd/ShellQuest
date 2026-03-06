package rules

import "github.com/dbd/ShellQuest/internal/domain/types"

type Actor interface {
	Stats() types.Stats
}

func AC(actor Actor) int {
	ac := 10
	ac += actor.Stats().Modifier(types.Dexterity)
	return ac
}
