package types

type GridGeneratorKind string

const (
	GeneratorCellularAutomata GridGeneratorKind = "pcg.area.cellularAutomata"
	GeneratorPerlin           GridGeneratorKind = "pcg.world.perlin"
)

type GridLayer struct {
	Kind        GridGeneratorKind
	ID          uint64 // used by generators to seed iterations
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
	Seed           uint64
	Algo           GridLayer
	PostProcessors []AreaGenerationPostProcessor
}

type AreaGenerationPostProcessor string

const (
	ThreeSideDelete AreaGenerationPostProcessor = "pcg.area.postprocessor.threeSideDelete" // remove tiles that are clear on three cardinal sides
)

type WorldGenerationSpec struct {
	Width         int
	Height        int
	Seed          uint64
	Elevation     []GridLayer
	Moisture      []GridLayer
	Temperature   TemperatureSpec
	SeaLevel      int // mille 500 = half the map
	PreProcessors []WorldGenerationPreProcessor
}

type TemperatureSpec struct {
	Layers            []GridLayer
	ElevationWeight   int
	TemperatureWeight int
}

type TerrainComponent uint64

const (
	TerrainElevation   TerrainComponent = 0
	TerrainMoisture    TerrainComponent = 1
	TerrainTemperature TerrainComponent = 2
)

type WorldGenerationPreProcessor string

const (
	OceanNorth WorldGenerationPreProcessor = "pcg.world.preprocessor.oceanNorth"
	OceanEast  WorldGenerationPreProcessor = "pcg.world.preprocessor.oceanEast"
	OceanSouth WorldGenerationPreProcessor = "pcg.world.preprocessor.oceanSouth"
	OceanWest  WorldGenerationPreProcessor = "pcg.world.preprocessor.oceanWest"
)
