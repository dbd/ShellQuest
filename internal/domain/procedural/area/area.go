package area

import (
	"maps"

	"github.com/dbd/ShellQuest/internal/domain/area"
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
	var a *area.Area
	var err error

	switch g.Spec.Algo {
	case types.AreaCellularAutomata:
		a, err = g.CellularAutomataGenerate()
	default:
		a, err = g.CellularAutomataGenerate()
	}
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
