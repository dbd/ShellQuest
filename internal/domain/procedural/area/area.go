package area

import (
	"maps"

	"github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/procedural/gridgen"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

type Generator struct {
	Spec   types.AreaGenerationSpec
	Rng    rand.RNG
	Spaces []area.Space
}

type GeneratedArea struct {
	Spaces         []area.Space
	Area           *area.Area
	WallDistance   map[types.Pos]int
	Rng            rand.RNG
	PostProcessors []types.AreaGenerationPostProcessor
}

func (g *Generator) Generate() (GeneratedArea, error) {
	a := area.New(g.Spec.Width, g.Spec.Height)
	grid := types.NewGrid[bool](g.Spec.Width, g.Spec.Height)
	var err error

	switch g.Spec.Algo.Kind {
	case types.GeneratorCellularAutomata:
		grid = gridgen.CellularAutomata(grid, g.Spec.Algo.FillRatio, g.Spec.Algo.Iterations, g.Rng)
	default:
		grid = gridgen.CellularAutomata(grid, g.Spec.Algo.FillRatio, g.Spec.Algo.Iterations, g.Rng)
	}
	gridToArea(grid, a)
	g.identifySpaces(a)
	wd := make(map[types.Pos]int)
	for _, s := range g.Spaces {
		maps.Copy(wd, s.WallDistances)
	}
	gw := GeneratedArea{Spaces: g.Spaces, Area: a, WallDistance: wd, Rng: g.Rng, PostProcessors: g.Spec.PostProcessors}
	gw.ConnectSpaces()
	gw.postProcessors()
	a.UpdateTiles(g.Spec.Seed)
	return gw, err
}

func gridToArea(grid *types.Grid[bool], ar *area.Area) {
	for pos, wall := range grid.Cells {
		if wall {
			ar.SetWall(pos)
		} else {
			ar.SetFloor(pos)
		}
	}
}
