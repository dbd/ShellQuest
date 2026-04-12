package world

import (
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
}

type WorldGenerator struct {
	Spec WorldGenerationSpec
	Rng  rand.RNG
}

func (g *WorldGenerator) Generate() (*domain_world.World, error) {
	var w *domain_world.World
	var err error

	switch g.Spec.Algo {
	case WorldCellularAutomata:
		w, err = g.CellularAutomataGenerate()
	default:
		w, err = g.CellularAutomataGenerate()
	}
	return w, err
}
