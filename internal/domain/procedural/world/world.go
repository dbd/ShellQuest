package world

import (
	"maps"

	area "github.com/dbd/ShellQuest/internal/domain/area"
	"github.com/dbd/ShellQuest/internal/domain/types"
	"github.com/dbd/ShellQuest/internal/rand"
)

type WorldGenerator struct {
	Spec   types.AreaGenerationSpec
	Rng    rand.RNG
	Spaces []area.Space
}

type GeneratedWorld struct {
	Spaces         []area.Space
	World          *area.Area
	WallDistance   map[types.Pos]int
	Rng            rand.RNG
	PostProcessors []types.AreaGenerationPostProcessor
}

func (g *WorldGenerator) Generate() (GeneratedWorld, error) {
	var w *area.Area
	var err error

	switch g.Spec.Algo {
	case types.AreaCellularAutomata:
		w, err = g.CellularAutomataGenerate()
	default:
		w, err = g.CellularAutomataGenerate()
	}
	g.identifySpaces(w)
	wd := make(map[types.Pos]int)
	for _, s := range g.Spaces {
		maps.Copy(wd, s.WallDistances)
	}
	gw := GeneratedWorld{Spaces: g.Spaces, World: w, WallDistance: wd, Rng: g.Rng, PostProcessors: g.Spec.PostProcessors}
	gw.ConnectSpaces()
	gw.postProcessors()
	w.UpdateTiles(g.Spec.Seed)
	return gw, err
}
