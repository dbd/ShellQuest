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
	area   *area.Area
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
	g.area = area.New(g.Spec.Width, g.Spec.Height)
	var err error
	g.generateWalls()

	wd := make(map[types.Pos]int)
	for _, s := range g.Spaces {
		maps.Copy(wd, s.WallDistances)
	}

	gw := GeneratedArea{Spaces: g.Spaces, Area: g.area, WallDistance: wd, Rng: g.Rng, PostProcessors: g.Spec.PostProcessors}
	gw.ConnectSpaces()
	gw.postProcessors()
	g.area.UpdateTiles(g.Spec.Seed)
	return gw, err
}

func (g *Generator) generateWalls() {
	ag := types.NewGrid[bool](g.Spec.Width, g.Spec.Height)

	switch g.Spec.Algo.Kind {
	case types.GeneratorCellularAutomata:
		ag = gridgen.CellularAutomata(ag, g.Spec.Algo, g.Rng)
	default:
		ag = gridgen.CellularAutomata(ag, g.Spec.Algo, g.Rng)
	}
	for pos, wall := range ag.Cells {
		if wall {
			g.area.SetWall(pos)
		} else {
			g.area.SetFloor(pos)
		}
	}
	g.identifySpaces(ag)
}
