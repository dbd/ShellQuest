package TestWorld

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
)

func NewDungeon() *world.World {
	w := world.New(20, 20)
	for y := range w.Width {
		for x := range w.Height {
			pos := types.Pos{X: x, Y: y}
			switch {
			case x == 0 || x == w.Height-1:
				w.SetWall(pos)
			case y == 0 || y == w.Width-1:
				w.SetWall(pos)
			default:
				w.SetFloor(pos)
			}
		}
	}
	return w
}
