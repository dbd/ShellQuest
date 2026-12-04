package area

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
)

func (ar *Area) Distance(start, end types.Pos) types.DistanceTiles {
	dx := start.X - end.X
	if dx < 0 {
		dx = -dx
	}

	dy := start.Y - end.Y
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return types.DistanceTiles(dx)
	}
	return types.DistanceTiles(dy)
}

func (ar *Area) IsAdjacent(start, end types.Pos) bool {
	return ar.Distance(start, end) == types.DistanceTiles(1)
}

func (ar *Area) InRange(start types.Pos, radius types.DistanceTiles) []types.Pos {
	positions := make([]types.Pos, 0, (2*radius+1)^2)

	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			pos := types.Pos{X: start.X + int(dx), Y: start.Y + int(dy)}
			if ar.Distance(start, pos) <= types.DistanceTiles(radius) && ar.InBounds(pos) {
				positions = append(positions, pos)
			}

		}

	}
	return positions
}

func (ar *Area) ActorDistance(start, end types.ActorID) types.DistanceTiles {
	return ar.Distance(ar.ActorPos[start], ar.ActorPos[end])
}
