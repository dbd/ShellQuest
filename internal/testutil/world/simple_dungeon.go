package TestWorld

import (
	"fmt"

	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
)

func NewSimpleWorld(actors []types.ActorID) *world.World {
	w := world.NewSimpleWorld()
	for i, a := range actors {
		err := w.PlaceActor(a, types.Pos{X: 1 + i*2, Y: 1 + i*2})
		if err != nil {
			fmt.Println(err.Error())
		}
	}
	return w
}
