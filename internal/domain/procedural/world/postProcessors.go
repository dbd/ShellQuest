package world

import (
	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (g *GeneratedWorld) postProcessors() {
	for _, pp := range g.PostProcessors {
		switch pp {
		case types.ThreeSideDelete:
			threeSideDelete(g.World)
		}

	}
}

func threeSideDelete(w *area.Area) {
	for y := 0; y < w.Height; y++ {
		for x := 0; x < w.Width; x++ {
			pos := types.Pos{X: x, Y: y}
			if w.IsPassable(pos) {
				continue
			}
			passable := 0
			for _, npos := range pos.Adjacent4() {
				if w.IsPassable(npos) {
					passable++
				}
			}
			if passable == 3 {
				w.SetFloor(pos)
			}
		}
	}

}
