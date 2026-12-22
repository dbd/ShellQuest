package gridgen

import (
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

func JitteredPoints(g *types.Grid[int], layer types.GridLayer, rng rand.RNG) *types.Grid[int] {
	yc := (g.Height + layer.Scale - 1) / layer.Scale
	xc := (g.Width + layer.Scale - 1) / layer.Scale
	for y := range yc {
		for x := range xc {
			h := min(layer.Scale, g.Height-y*layer.Scale)
			w := min(layer.Scale, g.Width-x*layer.Scale)
			tiles := cellPoints(rng.Seed(), types.Pos{X: x * layer.Scale, Y: y * layer.Scale}, w, h)
			for i, p := range tiles {
				g.Set(p, i)
			}

		}
	}
	return g
}

func cellPoints(seed uint64, corner types.Pos, width, height int) []types.Pos {
	x := uint64(corner.X)
	y := uint64(corner.Y)
	c := width * height
	tiles := make([]types.Pos, c)
	i := 0
	for yo := range uint64(height) {
		for xo := range uint64(width) {
			j := rand.Hash(seed, x, y, uint64(width), uint64(height), xo, yo) % uint64(i+1)
			p := types.Pos{X: int(x + xo), Y: int(y + yo)}
			tiles[i] = tiles[j]
			tiles[j] = p
			i++
		}
	}
	return tiles
}
