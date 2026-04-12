package world

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
)

func (g *WorldGenerator) CellularAutomataGenerate() (*domain_world.World, error) {
	w := domain_world.New(g.Spec.Width, g.Spec.Height)
	tilesToFill := int(float64(g.Spec.Height*g.Spec.Width) * g.Spec.FillRatio)
	fmt.Printf("Total tiles: %d\n", g.Spec.Height*g.Spec.Width)
	fmt.Printf("Total to fill: %d\n", tilesToFill)

	for x := 0; x < g.Spec.Width; x++ {
		w.SetWall(types.Pos{X: x, Y: 0})
		w.SetWall(types.Pos{X: x, Y: g.Spec.Height - 1})
	}
	for y := 0; y < g.Spec.Height; y++ {
		w.SetWall(types.Pos{X: 0, Y: y})
		w.SetWall(types.Pos{X: g.Spec.Width - 1, Y: y})
	}
	i := 0
	for i < tilesToFill {
		pos := types.Pos{
			X: g.Rng.Intn(g.Spec.Width),
			Y: g.Rng.Intn(g.Spec.Height),
		}
		if w.IsOpaque(pos) {
			continue
		}
		w.SetWall(pos)
		i++
	}

	for i := 0; i < g.Spec.Iterations; i++ {
		next := domain_world.New(g.Spec.Width, g.Spec.Height)
		for y := 0; y < w.Height; y++ {
			for x := 0; x < w.Width; x++ {
				pos := types.Pos{X: x, Y: y}
				if w.IsOpaque(pos) {
					next.SetWall(pos)
				}
				wallCount := 0
				floorCount := 0
				for _, n := range pos.Adjacent8() {
					if w.IsOpaque(n) {
						wallCount++
					} else {
						floorCount++
					}

				}
				if wallCount >= 5 {
					next.SetWall(pos)
					continue
				}
				if floorCount >= 6 {
					next.SetFloor(pos)
				}
			}
		}
		w = next
		for x := 0; x < g.Spec.Width; x++ {
			w.SetWall(types.Pos{X: x, Y: 0})
			w.SetWall(types.Pos{X: x, Y: g.Spec.Height - 1})
		}
		for y := 0; y < g.Spec.Height; y++ {
			w.SetWall(types.Pos{X: 0, Y: y})
			w.SetWall(types.Pos{X: g.Spec.Width - 1, Y: y})
		}
	}

	return w, nil

}
