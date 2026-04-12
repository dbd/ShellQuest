package main

import (
	"fmt"

	pcg_world "github.com/dbd/ShellQuest/internal/domain/procedural/world"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/ui/tui"
)

func main() {
	spec := pcg_world.WorldGenerationSpec{
		Width:      40,
		Height:     40,
		FillRatio:  0.40,
		Iterations: 5,
		Algo:       pcg_world.WorldCellularAutomata,
	}
	//rng := rand.NewSeeded(uint64(random.IntN(10000)))
	rng := rand.NewSeeded(uint64(976))
	gen := pcg_world.WorldGenerator{
		Spec: spec,
		Rng:  rng,
	}

	w, err := gen.Generate()
	if err != nil {
		panic(err)
	}

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			if w.IsOpaque(types.Pos{X: x, Y: y}) {
				fmt.Print(tui.GetWallBorderCharacter(w, x, y))
			} else {
				fmt.Print("·")
			}
		}
		fmt.Println()
	}
}
