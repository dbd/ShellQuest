package types

type WorldAlgorithm string

const (
	WorldCellularAutomata WorldAlgorithm = "pcg.world.cellularAutomata"
)

type WorldGenerationSpec struct {
	Width          int
	Height         int
	FillRatio      float64
	Iterations     int
	Algo           WorldAlgorithm
	Seed           uint64
	PostProcessors []WorldGenerationPostProcessor
}

type WorldGenerationPostProcessor string

const (
	ThreeSideDelete WorldGenerationPostProcessor = "ThreeSideDelete" // remove tiles that are clear on three cardinal sides
)
