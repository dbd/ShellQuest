package world

import (
	"maps"

	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

type WorldGenerator struct {
	Spec   types.WorldGenerationSpec
	Rng    rand.RNG
	Spaces []domain_world.Space
}

type GeneratedWorld struct {
	Spaces         []domain_world.Space
	World          *domain_world.World
	WallDistance   map[types.Pos]int
	Rng            rand.RNG
	PostProcessors []types.WorldGenerationPostProcessor
}

func (g *WorldGenerator) Generate() (GeneratedWorld, error) {
	var w *domain_world.World
	var err error

	switch g.Spec.Algo {
	case types.WorldCellularAutomata:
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
