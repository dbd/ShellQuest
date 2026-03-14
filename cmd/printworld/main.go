package main

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
	testworld "github.com/dbd/ShellQuest/internal/testutil/world"
)

func main() {
	a1 := types.NewActorID()
	a2 := types.NewActorID()

	w := testworld.NewSimpleWorld([]types.ActorID{a1, a2})

	labels := map[types.ActorID]rune{
		a1: 'A',
		a2: 'B',
	}

	fmt.Print(w.Print(labels))
}
