package main

import (
	"fmt"
	random "math/rand/v2"
	"slices"
	"strconv"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	pcg_area "github.com/dbd/ShellQuest/internal/domain/procedural/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
	"github.com/dbd/ShellQuest/internal/ui/tui"
)

func main() {
	spec := types.AreaGenerationSpec{
		Width:  60,
		Height: 60,
		Algo:   types.GridLayer{Kind: types.GeneratorCellularAutomata, FillRatio: 400, Iterations: 6},
	}
	_ = random.IntN(10)
	rng := rand.NewSeeded(uint64(random.IntN(10000)))
	//rng := rand.NewSeeded(uint64(5231))
	gen := pcg_area.Generator{
		Spec: spec,
		Rng:  rng,
	}

	gw, err := gen.Generate()
	if err != nil {
		panic(err)
	}
	w := gw.Area
	lipgloss.Writer.Profile = colorprofile.TrueColor
	colors := []string{}

	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			var color string
			pos := types.Pos{X: x, Y: y}
			for i, space := range gw.Spaces {
				if slices.ContainsFunc(space.Tiles, func(p types.Pos) bool {
					return p == pos
				}) {
					color = strconv.Itoa((i + 1) * 13)
					if !slices.Contains(colors, color) {
						colors = append(colors, color)
					}
				}
			}
			if w.IsOpaque(pos) {
				fmt.Print(tui.WallTiles[types.TileKey{Type: types.TileWall, Mask: w.Tiles[pos].Mask}])
			} else {
				char := "·"
				if op, ok := gw.WallDistance[pos]; ok {
					char = strconv.Itoa(op)
				}
				_, err := lipgloss.Print(lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(char))
				if err != nil {
					panic(err)
				}
			}
		}
		fmt.Println()
	}
	for i, color := range colors {
		_, err := lipgloss.Print(lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(fmt.Sprintf("%d", i)))
		if err != nil {
			panic(err)
		}
		fmt.Printf(",")
	}
	fmt.Println(rng.Seed())
}
