package types

type AreaAlgorithm string

const (
	AreaCellularAutomata AreaAlgorithm = "pcg.area.cellularAutomata"
)

type AreaGenerationSpec struct {
	Width          int
	Height         int
	FillRatio      int // mille 400 = .400
	Iterations     int
	Algo           AreaAlgorithm
	Seed           uint64
	PostProcessors []AreaGenerationPostProcessor
}

type AreaGenerationPostProcessor string

const (
	ThreeSideDelete AreaGenerationPostProcessor = "ThreeSideDelete" // remove tiles that are clear on three cardinal sides
)
