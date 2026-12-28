package world

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

func (g *GeneratedWorld) preProcessors() {
	for _, p := range g.PreProcessors {
		switch p {
		case types.OceanNorth:
			preProcessOceanEdge(g.World, types.MaskN, g.Rng)
		case types.OceanEast:
			preProcessOceanEdge(g.World, types.MaskE, g.Rng)
		case types.OceanWest:
			preProcessOceanEdge(g.World, types.MaskW, g.Rng)
		case types.OceanSouth:
			preProcessOceanEdge(g.World, types.MaskS, g.Rng)
		}
	}
}

func preProcessOceanEdge(w *world.World, edge int, rng rand.RNG) {
	depth := max(w.Height/10-2, 1)
	skew := [3]types.Pos{
		{X: 0, Y: -1},
		{X: 0, Y: 0},
		{X: 0, Y: 1},
	}
	if edge == types.MaskE || edge == types.MaskW {
		depth = max(w.Width/10-2, 1)
		skew = [3]types.Pos{
			{X: -1, Y: 0},
			{X: 0, Y: 0},
			{X: 1, Y: 0},
		}
	}

	var start types.Pos
	var end types.Pos

	switch edge {
	case types.MaskN:
		start = types.Pos{X: 0, Y: depth}
		end = types.Pos{X: w.Width - 1, Y: depth}
	case types.MaskE:
		start = types.Pos{X: w.Width - 1 - depth, Y: 0}
		end = types.Pos{X: w.Width - 1 - depth, Y: w.Height - 1}
	case types.MaskW:
		start = types.Pos{X: depth, Y: 0}
		end = types.Pos{X: depth, Y: w.Height - 1}
	case types.MaskS:
		start = types.Pos{X: 0, Y: w.Height - 1 - depth}
		end = types.Pos{X: w.Width - 1, Y: w.Height - 1 - depth}
	}

	path := append(start.Path(end), start, end)
	for _, s := range path {
		p := s.Add(skew[rng.Intn(3)])
		w.SetTileOcean(p)
		switch edge {
		case types.MaskN:
			for y := range p.Y {
				w.SetTileOcean(types.Pos{X: p.X, Y: y})
			}
		case types.MaskE:
			for x := range w.Width - p.X {
				w.SetTileOcean(types.Pos{X: p.X + x, Y: p.Y})
			}
		case types.MaskW:
			for x := range p.X {
				w.SetTileOcean(types.Pos{X: x, Y: p.Y})
			}
		case types.MaskS:
			for y := range w.Height - p.Y {
				w.SetTileOcean(types.Pos{X: p.X, Y: p.Y + y})
			}
		}
	}
}
