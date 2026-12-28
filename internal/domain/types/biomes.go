package types

type BiomeKind string

const (
	BiomeUnknown    BiomeKind = "biome.unknown"
	BiomeOcean      BiomeKind = "biome.ocean"
	BiomeLake       BiomeKind = "biome.lake"
	BiomeMountain   BiomeKind = "biome.mountain"
	BiomeTundra     BiomeKind = "biome.tundra"
	BiomeDesert     BiomeKind = "biome.desert"
	BiomeDarkForest BiomeKind = "biome.dark_forest"
	BiomeForest     BiomeKind = "biome.forest"
	BiomeSwamp      BiomeKind = "biome.swamp"
	BiomeGrassland  BiomeKind = "biome.grassland"
	BiomeJungle     BiomeKind = "biome.jungle"
	BiomeTaiga      BiomeKind = "biome.taiga"
	BiomeSavanna    BiomeKind = "biome.savanna"
	BiomeGlacier    BiomeKind = "biome.glacier"
	BiomeCoast      BiomeKind = "biome.coast"
	BiomeBriar      BiomeKind = "biome.briar"
)

var (
	BiomesWater = []BiomeKind{
		BiomeOcean,
		BiomeLake,
	}
	BiomesLand = []BiomeKind{
		BiomeMountain,
		BiomeTundra,
		BiomeDesert,
		BiomeForest,
		BiomeSwamp,
		BiomeGrassland,
		BiomeJungle,
		BiomeTaiga,
		BiomeSavanna,
		BiomeGlacier,
		BiomeCoast,
		BiomeBriar,
		BiomeDarkForest,
	}
)

type Biome struct {
	Kind        BiomeKind
	Default     bool
	Elevation   Range
	Moisture    Range
	Temperature Range
	Neighbors   []BiomeKind // for biomes that spawn near others - coasts, briars
	Distance    Range       // width of things like coasts
	From        BiomeKind
	Size        Range
	Chance      int // mille
}
