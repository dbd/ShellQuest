package main

import (
	"fmt"

	pcg_world "github.com/dbd/ShellQuest/internal/domain/procedural/world"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func main() {
	// a1 := types.NewActorID()
	// a2 := types.NewActorID()
	spec := pcg_world.WorldGenerationSpec{
		Width:      40,
		Height:     40,
		FillRatio:  0.40,
		Iterations: 5,
		Algo:       pcg_world.WorldCellularAutomata,
	}
	rng := rand.NewSeeded(12397)
	gen := pcg_world.WorldGenerator{
		Spec: spec,
		Rng:  rng,
	}

	w, err := gen.Generate()
	if err != nil {
		panic(err)
	}

	labels := map[types.ActorID]rune{}

	fmt.Print(w.Print(labels))
}
