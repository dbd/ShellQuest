package gridgen

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func CellularAutomata(g *types.Grid[bool], layer types.GridLayer, rng rand.RNG) *types.Grid[bool] {
	fillRatio := layer.FillRatio
	iterations := layer.Iterations
	tilesToFill := g.Height * g.Width * fillRatio / 1000

	for x := 0; x < g.Width; x++ {
		g.Set(types.Pos{X: x, Y: 0}, true)
		g.Set(types.Pos{X: x, Y: g.Height - 1}, true)
	}
	for y := 0; y < g.Height; y++ {
		g.Set(types.Pos{X: 0, Y: y}, true)
		g.Set(types.Pos{X: g.Width - 1, Y: y}, true)
	}
	i := 0
	for i < tilesToFill {
		pos := types.Pos{
			X: rng.Intn(g.Width),
			Y: rng.Intn(g.Height),
		}
		if g.Cell(pos) {
			continue
		}
		g.Set(pos, true)
		i++
	}

	for i := 0; i < iterations; i++ {
		next := types.NewGrid[bool](g.Width, g.Height)
		for y := 0; y < g.Height; y++ {
			for x := 0; x < g.Width; x++ {
				pos := types.Pos{X: x, Y: y}
				if g.Cell(pos) {
					next.Set(pos, true)
				}
				wallCount := 0
				floorCount := 0
				for _, n := range pos.Adjacent8() {
					if g.Cell(n) || !g.InBounds(n) {
						wallCount++
					} else {
						floorCount++
					}

				}
				if wallCount >= 5 {
					next.Set(pos, true)
					continue
				}
				if floorCount >= 6 {
					next.Set(pos, false)
				}
			}
		}
		g.Cells = next.Cells
		for x := 0; x < g.Width; x++ {
			g.Set(types.Pos{X: x, Y: 0}, true)
			g.Set(types.Pos{X: x, Y: g.Height - 1}, true)
		}
		for y := 0; y < g.Height; y++ {
			g.Set(types.Pos{X: 0, Y: y}, true)
			g.Set(types.Pos{X: g.Width - 1, Y: y}, true)
		}
	}
	return g
}
