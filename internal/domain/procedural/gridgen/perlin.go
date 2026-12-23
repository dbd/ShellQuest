package gridgen

import (
	"github.com/dbd/ShellQuest/internal/domain/procedural/grid"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

// one is 1.0 in the 16-bit fixed point used inside a sample: a position
// within a cell runs from 0 to one.
const one = 65536

// gradients are the 8 slopes a lattice point can have, picked by the low 3
// bits of its hash. The order comes from Adjacent8, so reordering Adjacent8
// changes every generated world.
var gradients = types.Pos{X: 0, Y: 0}.Adjacent8()

// Perlin fills g with Perlin noise and returns it. Each octave places lattice
// points every cell tiles (Scale, halved each octave) and gives each a hashed
// slope; a tile's value blends the slopes of the four lattice points around
// it. The octaves are combined as a weighted average, each weighted
// Persistence per-mille of the one before.
func Perlin(g *types.Grid[uint64], layer types.GridLayer, rng rand.RNG) *types.Grid[uint64] {
	seed := rand.Hash(rng.Seed(), layer.ID)
	scale := layer.Scale
	octaves := layer.Octaves
	persistence := layer.Persistence

	var grids []*types.Grid[uint64]
	var weights []int
	weight := 1000

	for o := 0; o < octaves; o++ {
		// Each octave halves the spacing. At spacing 1 every tile is a
		// lattice point, where Perlin is always the middle value, so the
		// octave would add nothing.
		cell := scale >> o
		if cell < 2 {
			break
		}

		// Shift this octave's lattice by a hashed amount so its lattice
		// points don't line up with the earlier octaves'. Without it, every
		// tile on octave 0's lattice would be the middle value in every octave.
		ox := int(rand.Hash(seed, uint64(o), 0) % uint64(cell))
		oy := int(rand.Hash(seed, uint64(o), 1) % uint64(cell))

		// Sample every tile for this octave into its own grid.
		og := types.NewGrid[uint64](g.Width, g.Height)
		for y := range g.Height {
			for x := range g.Width {
				og.Set(types.Pos{X: x, Y: y}, oct(seed, o, cell, types.Pos{X: x + ox, Y: y + oy}))
			}
		}
		grids = append(grids, og)
		weights = append(weights, weight)
		// The next octave keeps persistence per-mille of this one's weight.
		weight = weight * persistence / 1000
	}
	// Weighted average of the octaves, copied into g.
	combined := grid.CombineUint64(grids, weights)
	for p, v := range combined.Cells {
		g.Set(p, v)
	}

	return g
}

// oct samples one octave of Perlin noise at pos, a tile already shifted by
// the octave's offset. c is the octave's lattice spacing in tiles.
func oct(seed uint64, octave, c int, pos types.Pos) uint64 {
	x := int64(pos.X)
	y := int64(pos.Y)
	cell := int64(c)
	o := int64(octave)
	// The cell holding pos, named by its top-left lattice point.
	cx := x / cell
	cy := y / cell
	// Where pos sits inside that cell, as a fixed-point fraction from 0 to
	// one: (x % cell) / cell, scaled up by 2^16 before dividing.
	fx := (x % cell) << 16 / cell
	fy := (y % cell) << 16 / cell

	// Each corner's slope, dotted with the offset from that corner to pos.
	// A corner's contribution is zero at the corner itself and grows along
	// its slope.
	g00 := dot(hash(seed, cx, cy, o)&7, fx, fy)
	g10 := dot(hash(seed, cx+1, cy, o)&7, fx-one, fy)
	g01 := dot(hash(seed, cx, cy+1, o)&7, fx, fy-one)
	g11 := dot(hash(seed, cx+1, cy+1, o)&7, fx-one, fy-one)
	// Blend the four contributions, first along x, then along y. The fade
	// curve makes the blend flat at the cell edges, so neighbouring cells
	// join without a visible crease.
	u, v := fade(fx), fade(fy)
	top := blend(g00, g10, u)
	bottom := blend(g01, g11, u)
	n := blend(top, bottom, v)
	// n is signed and stays within ±2^17. Move it to 0..2^18 and shift it up
	// into uint64; 2^18 << 45 is 2^63, so it can't overflow.
	return uint64(n+1<<17) << 45
}

// hash gives the lattice point (cx, cy) of an octave its hash; the low 3 bits
// pick its gradient.
func hash(seed uint64, cx, cy, o int64) uint64 {
	return rand.Hash(seed, uint64(o), uint64(cx), uint64(cy))
}

// dot is the dot product of gradient i with the offset (dx, dy), in fixed point.
func dot(i uint64, dx, dy int64) int64 {
	p := gradients[i]
	return int64(p.X)*dx + int64(p.Y)*dy
}

// fade is Perlin's 6t^5 - 15t^4 + 10t^3 curve in 16-bit fixed point: 0 maps
// to 0, one maps to one, and the slope is zero at both ends. Each power is
// shifted back down by 16 so the products stay inside int64.
func fade(t int64) int64 {
	t2 := (t * t) >> 16
	t3 := (t2 * t) >> 16
	t4 := (t3 * t) >> 16
	t5 := (t4 * t) >> 16
	return 6*t5 - 15*t4 + 10*t3
}

// blend moves from a toward b by the fixed-point fraction w: a at w = 0, b at
// w = one.
func blend(a, b, w int64) int64 {
	return a + (((b - a) * w) >> 16)
}
