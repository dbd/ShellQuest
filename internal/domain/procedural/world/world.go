package world

import (
	"maps"

	"github.com/dbd/ShellQuest/internal/domain/types"
	domain_world "github.com/dbd/ShellQuest/internal/domain/world"
	"github.com/dbd/ShellQuest/internal/rand"
)

type WorldAlgorithm string

const (
	WorldCellularAutomata WorldAlgorithm = "pcg.world.cellularAutomata"
)

type WorldGenerationSpec struct {
	Width      int
	Height     int
	FillRatio  float64
	Iterations int
	Algo       WorldAlgorithm
	Seed       uint64
}

type WorldGenerator struct {
	Spec   WorldGenerationSpec
	Rng    rand.RNG
	Spaces []Space
}

type GeneratedWorld struct {
	Spaces       []Space
	World        *domain_world.World
	WallDistance map[types.Pos]int
	Rng          rand.RNG
}

func (g *WorldGenerator) Generate() (GeneratedWorld, error) {
	var w *domain_world.World
	var err error

	switch g.Spec.Algo {
	case WorldCellularAutomata:
		w, err = g.CellularAutomataGenerate()
	default:
		w, err = g.CellularAutomataGenerate()
	}
	g.identifySpaces(w)
	wd := make(map[types.Pos]int)
	for _, s := range g.Spaces {
		maps.Copy(wd, s.WallDistances)
	}
	gw := GeneratedWorld{Spaces: g.Spaces, World: w, WallDistance: wd, Rng: g.Rng}
	gw.ConnectSpaces()
	return gw, err
}
