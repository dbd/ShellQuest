package types

type GridGeneratorKind string

const (
	GeneratorCellularAutomata GridGeneratorKind = "pcg.area.cellularAutomata"
	GeneratorPerlin           GridGeneratorKind = "pcg.world.perlin"
)

type GridLayer struct {
	Kind        GridGeneratorKind
	Scale       int
	Weight      int
	Octaves     int
	Persistence int // mille 400 = .400
	Iterations  int
	FillRatio   int // mille 400 = .400
}

type AreaGenerationSpec struct {
	Width          int
	Height         int
	Algo           GridLayer
	Seed           uint64
	PostProcessors []AreaGenerationPostProcessor
}

type AreaGenerationPostProcessor string

const (
	ThreeSideDelete AreaGenerationPostProcessor = "ThreeSideDelete" // remove tiles that are clear on three cardinal sides
)
