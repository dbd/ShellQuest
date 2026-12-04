package world

import (
	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (g *WorldGenerator) CellularAutomataGenerate() (*area.Area, error) {
	ar := area.New(g.Spec.Width, g.Spec.Height)
	tilesToFill := int(float64(g.Spec.Height*g.Spec.Width) * g.Spec.FillRatio)

	for x := 0; x < g.Spec.Width; x++ {
		ar.SetWall(types.Pos{X: x, Y: 0})
		ar.SetWall(types.Pos{X: x, Y: g.Spec.Height - 1})
	}
	for y := 0; y < g.Spec.Height; y++ {
		ar.SetWall(types.Pos{X: 0, Y: y})
		ar.SetWall(types.Pos{X: g.Spec.Width - 1, Y: y})
	}
	i := 0
	for i < tilesToFill {
		pos := types.Pos{
			X: g.Rng.Intn(g.Spec.Width),
			Y: g.Rng.Intn(g.Spec.Height),
		}
		if ar.IsOpaque(pos) {
			continue
		}
		ar.SetWall(pos)
		i++
	}

	for i := 0; i < g.Spec.Iterations; i++ {
		next := area.New(g.Spec.Width, g.Spec.Height)
		for y := 0; y < ar.Height; y++ {
			for x := 0; x < ar.Width; x++ {
				pos := types.Pos{X: x, Y: y}
				if ar.IsOpaque(pos) {
					next.SetWall(pos)
				}
				wallCount := 0
				floorCount := 0
				for _, n := range pos.Adjacent8() {
					if ar.IsOpaque(n) {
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
		ar = next
		for x := 0; x < g.Spec.Width; x++ {
			ar.SetWall(types.Pos{X: x, Y: 0})
			ar.SetWall(types.Pos{X: x, Y: g.Spec.Height - 1})
		}
		for y := 0; y < g.Spec.Height; y++ {
			ar.SetWall(types.Pos{X: 0, Y: y})
			ar.SetWall(types.Pos{X: g.Spec.Width - 1, Y: y})
		}
	}

	return ar, nil

}
