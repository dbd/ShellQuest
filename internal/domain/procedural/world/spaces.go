package world

import (
	"github.com/dbd/ShellQuest/internal/domain/procedural/grid"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/domain/world"
)

// identifySpaces finds the world's spaces, each a connected region of one biome.
func (g *Generator) identifySpaces() {
	bg := types.NewGrid[types.BiomeKind](g.Spec.Width, g.Spec.Height)
	for pos, tile := range g.world.Tiles {
		bg.Set(pos, tile.Biome)
	}

	visited := make(map[types.Pos]bool)

	var spaces []world.Space

	id := 0

	for y := 0; y < g.Spec.Height; y++ {
		for x := 0; x < g.Spec.Width; x++ {
			pos := types.Pos{X: x, Y: y}
			if visited[pos] {
				continue
			}
			s := world.Space{ID: id, Biome: bg.Cell(pos)}
			s.Tiles = grid.FloodFill(bg, pos, visited)
			s.WallDistances, s.Centers = grid.EdgeDistances(bg, s.Tiles)
			spaces = append(spaces, s)
			id++
		}
	}
	g.world.Spaces = spaces
}
