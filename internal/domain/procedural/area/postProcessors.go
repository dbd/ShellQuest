package area

import (
	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (g *GeneratedArea) postProcessors() {
	for _, pp := range g.PostProcessors {
		switch pp {
		case types.ThreeSideDelete:
			threeSideDelete(g.Area)
		}

	}
}

func threeSideDelete(a *area.Area) {
	for y := 0; y < a.Height; y++ {
		for x := 0; x < a.Width; x++ {
			pos := types.Pos{X: x, Y: y}
			if a.IsPassable(pos) {
				continue
			}
			passable := 0
			for _, npos := range pos.Adjacent4() {
				if a.IsPassable(npos) {
					passable++
				}
			}
			if passable == 3 {
				a.SetFloor(pos)
			}
		}
	}

}
