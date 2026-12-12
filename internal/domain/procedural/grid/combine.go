package grid

import (
	"math/bits"

	"github.com/dbd/ShellQuest/internal/domain/types"
)

func CombineUint64(grids []*types.Grid[uint64], weights []int) *types.Grid[uint64] {
	width := grids[0].Width
	height := grids[0].Height
	for _, g := range grids {
		if g.Width != width || g.Height != height {
			panic("trying to combine grids that are not the same size")
		}
	}
	if len(grids) != len(weights) {
		panic("trying to combine grids with mismatch len weights")
	}
	tw := uint64(0)
	for _, we := range weights {
		if we > 0 {
			tw += uint64(we)
		}
	}
	if tw == 0 {
		panic("trying to combine grids with no positive weights")
	}
	og := types.NewGrid[uint64](width, height)
	for y := range height {
		for x := range width {
			pos := types.Pos{X: x, Y: y}
			var hi, lo, carry uint64
			// weighted average of all grids for pos
			for i, g := range grids {
				w := weights[i]
				if w < 1 {
					continue
				}
				// multiply the value and the weight
				// Mul64 returns the 128bit result in hi and lo
				phi, plo := bits.Mul64(g.Cells[pos], uint64(w))
				// add plo into lo
				lo, carry = bits.Add64(lo, plo, 0)
				// adds phi back to hi using the carry
				hi, _ = bits.Add64(hi, phi, carry)
			}
			// divide the high and low 128bit by total weight
			// q is the quotient and the remainder is dropped
			q, _ := bits.Div64(hi, lo, tw)
			og.Cells[pos] = q
		}
	}
	return og
}
