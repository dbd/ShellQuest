package main

import (
	"fmt"
	"slices"
	"strconv"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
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
		Iterations: 6,
		Algo:       pcg_world.WorldCellularAutomata,
	}
	//rng := rand.NewSeeded(uint64(random.IntN(10000)))
	rng := rand.NewSeeded(uint64(977))
	gen := pcg_world.WorldGenerator{
		Spec: spec,
		Rng:  rng,
	}

	gw, err := gen.Generate()
	if err != nil {
		panic(err)
	}
	w := gw.World
	lipgloss.Writer.Profile = colorprofile.TrueColor

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			var color string
			pos := types.Pos{X: x, Y: y}
			for i, space := range gw.Spaces {
				if slices.ContainsFunc(space.Tiles, func(p types.Pos) bool {
					return p == pos
				}) {
					color = strconv.Itoa((i + 1) * 13)
				}
			}
			if w.IsOpaque(pos) {
				fmt.Print(tui.GetWallBorderCharacter(w, x, y))
			} else {
				char := "·"
				if op, ok := gw.WallDistance[pos]; ok {
					char = strconv.Itoa(op)
				}
				lipgloss.Print(lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(char))
			}
		}
		fmt.Println()
	}
}
